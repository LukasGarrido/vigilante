# Alertas

Se construyen en dos etapas sobre los mismos eventos.

## Paso 4: job en cola

Un listener encola `SendAlert` al recibir `SiteWentDown` o `SiteRecovered`. El correo sale al primer cambio de estado, sin esperar.

El envío va en la cola para no frenar las revisiones. Se reintenta hasta 3 veces y llega al dueño del sitio.

En desarrollo los correos van a Mailpit (<http://localhost:8025>), que los guarda sin enviarlos. Laravel Go v0.2.0 solo trae `resend`, `ses`, `log` y `failover`, así que el mailer `smtp` es un transporte propio (`mails/smtp.go`), registrado en `bootstrap/app.go`.

## Paso 6: workflow durable

El listener de `SiteWentDown` pasa a iniciar un workflow por incidente, con `workflow.StartOnce` y una clave derivada del id del incidente.

```
primer fallo
  └─ Sleep 2 min
       └─ revisar de nuevo
            ├─ responde     → cerrar incidente, sin correo
            └─ sigue caído  → marcar confirmed_at
                              correo "caído"
                              WaitFor(recuperación)
                              correo "recuperado"
```

- Mientras duerme o espera, el workflow no ocupa un worker.
- Cada acción va en un paso (`run.Step` o `run.Do`) con nombre único, para que no se repita si el proceso se reinicia.
- La revisión repetida usa `monitor` y registra el resultado igual que `sites:check`.

## Quién avisa de la recuperación

`sites:check` sigue siendo quien detecta que el sitio volvió. El listener de `SiteRecovered` llama a `workflow.Resume` con el `recovery_token` del incidente. En esta etapa ya no envía el correo directamente.

## Casos a cubrir con pruebas

| Caso | Resultado esperado |
|---|---|
| Se recupera antes de los 2 minutos | Ningún correo |
| Se recupera entre confirmar y empezar a esperar | El workflow relee el incidente tras guardar el token y no se queda esperando |
| El worker se reinicia a mitad | No se repiten correos ya enviados |
| El sitio se borra con un incidente abierto | El workflow se cancela o termina sin enviar |
| Dos fallos seguidos | Un solo incidente y un solo workflow |
