# Alertas

El correo lo envía un workflow durable por incidente (`backend/workflows/incident.go`). Reemplaza al job `SendAlert` del paso 4, que avisaba al primer cambio de estado, sin esperar.

## El workflow

```
primer fallo
  └─ Sleep 2 min
       └─ paso "confirm": revisar de nuevo
            ├─ responde     → cerrar incidente, sin correo
            └─ sigue caído  → marcar confirmed_at
                              paso "alert down": correo "caído" y down_alerted_at
                              WaitFor(recuperación)
                              paso "alert recovery": correo "recuperado" y recovery_alerted_at
```

- Mientras duerme o espera, el workflow no ocupa un worker.
- Cada acción va en un paso (`run.Step` o `run.Do`) con nombre único, para que no se repita si el proceso se reinicia.
- La revisión repetida usa el cliente protegido de `monitor` y registra el resultado igual que `sites:check`.
- Lo ya enviado se lee de `incidents`, así que una ejecución nueva sigue donde quedó la anterior.

## Quién lo inicia y lo despierta

`monitor` solo emite eventos. Los listeners (`listeners/incidents.go`) hablan con el workflow:

| Evento | Acción |
|---|---|
| `SiteWentDown` | `workflows.Start`: `StartOnce` con la clave `incidents.{id}` |
| `SiteRecovered` | `workflow.Resume` con `true`: envía el correo "recuperado" |
| `IncidentDiscarded` | `workflow.Resume` con `false`: termina sin enviar |

El token es `incidents.{id}.recovered`: se deriva del id, no se guarda en la base de datos.

Un `Resume` que llega antes del `WaitFor` se pierde, salvo que la ejecución haya reclamado el token al empezar. Por eso se inicia con `workflow.ClaimToken`: la señal queda guardada hasta que el workflow la espere.

Un incidente se descarta (`discarded_at`) cuando se borra el sitio o cambia su URL, porque la caída era de la dirección anterior.

## Avisos pendientes

La tarea `resend-alerts` (cada minuto, `workflows/resend.go`) busca avisos con más de 10 minutos sin enviar:

| Falta | Qué hace |
|---|---|
| El correo "caído" de un incidente abierto | Inicia el workflow |
| El correo "recuperado" de un incidente cerrado | Despierta al workflow; si ya no existe, inicia otro |

Cubre dos casos: el proceso muere entre guardar el incidente e iniciar el workflow, o el envío falla en sus 3 intentos. Si el proceso muere entre enviar y anotarlo, el correo puede repetirse: es preferible a perderlo.

`resend-alerts` no actúa sobre una ejecución que sigue sin terminar y se quedó dormida porque se perdió su trabajo en la cola. De eso se encarga `workflow:recover` (cada 5 minutos). `workflow:prune` borra a diario las ejecuciones terminadas; el historial queda en `incidents`.

Un incidente que se cerró sin haber avisado la caída no genera ningún correo.

## Envío

En desarrollo los correos van a Mailpit (<http://localhost:8025>), que los guarda sin enviarlos. Laravel Go v0.2.0 solo trae `resend`, `ses`, `log` y `failover`, así que el mailer `smtp` es un transporte propio (`mails/smtp.go`), registrado en `bootstrap/app.go`. Llegan al dueño del sitio.

## Alertas de máquinas

Más simples que las de sitios: una tarea (`machine-alerts`, cada minuto, en `backend/machines/alerts.go`) compara el estado de cada máquina con lo ya avisado y envía lo que cambió. Lo avisado se guarda en `machines` y evita repetir el correo.

| Situación | Correo | Se anota en |
|---|---|---|
| Sin datos durante 5 minutos (solo si ya envió alguno) | "dejó de enviar datos" | `offline_alerted_at` |
| Vuelve a enviar | "volvió a enviar datos" | Borra `offline_alerted_at` |
| Disco al 90 % o más | "disco casi lleno" | `disk_alerted_at` |
| Disco por debajo del 85 % | Ninguno | Borra `disk_alerted_at` |

Entre el 85 % y el 90 % no se avisa de nuevo, para que un disco que oscila no envíe un correo cada vez. Si el correo falla no se anota nada y la tarea lo reintenta al minuto siguiente. Las marcas se escriben columna a columna: un reporte que llega a la vez no las pisa.

## Casos a cubrir con pruebas

En `backend/workflows/` (`incident_test.go`, `resend_test.go`) y `backend/monitor/incident_test.go`.

| Caso | Resultado esperado |
|---|---|
| Se recupera antes de los 2 minutos | Ningún correo |
| La segunda revisión ya responde | Ningún correo |
| Se recupera entre confirmar y empezar a esperar | La señal queda guardada y se envía "recuperado" |
| El worker se reinicia a mitad | No se repiten correos ya enviados |
| El sitio se borra o cambia de URL con un incidente abierto | El workflow termina sin enviar más |
| Dos fallos seguidos | Un solo incidente y un solo workflow |
| El workflow no llegó a iniciarse o perdió la recuperación | `resend-alerts` envía lo que falta |
