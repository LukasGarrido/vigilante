# Arquitectura

## Stack

| Pieza | Elección |
|---|---|
| Backend | Laravel Go (beta), Go 1.27 o superior |
| Frontend | Inertia + React + TypeScript + Tailwind (el que trae un proyecto nuevo) |
| Base de datos | PostgreSQL |
| Colas | driver `database` (sin Redis al empezar) |
| Tiempo real | servidor WebSocket compatible con Reverb + Echo |
| Correo en desarrollo | Mailpit, o el mailer `log` (ver [pendientes](06-referencias.md#por-confirmar)) |

## Procesos

Un solo código que arranca en varios modos:

```
 navegador ──HTTP──▶ web ──────┐
     ▲                         │
     └──WebSocket── reverb ◀───┤ eventos
                               │
 scheduler ──cada minuto──▶ sites:check ──▶ PostgreSQL
                               │                ▲
                               └─encola──▶ worker (correos y workflows)
```

| Servicio del compose | Qué hace |
|---|---|
| `web` | Sirve la aplicación |
| `worker` | Procesa la cola: correos, broadcasts y workflows |
| `scheduler` | Dispara `sites:check` cada minuto |
| `reverb` | Mantiene los WebSockets |
| `postgres` | Datos, cola y estado de los workflows |
| `mailpit` | Recibe los correos de desarrollo |
| `target` | Sitio de prueba que se apaga y enciende |

## Estructura de carpetas

Sigue las convenciones del framework y añade `monitor/`:

```
bootstrap/app.go
routes/            web.go, channels.go
handlers/sites/    CRUD y panel
models/            user.go, site.go, check.go, incident.go
monitor/           probe.go, guard.go, record.go
commands/          check_sites.go, schedule.go
events/            site_went_down.go, site_recovered.go
listeners/         reaccionan a esos eventos
jobs/              send_alert.go
workflows/         incident.go
mails/             site_down.go, site_recovered.go
policies/          cada usuario ve solo sus sitios
resources/js/      pages/sites/
database/          migrations/
tests/             feature/
```

## Responsabilidades de `monitor/`

| Archivo | Responsabilidad |
|---|---|
| `probe.go` | Hace una revisión y devuelve el resultado. No toca la base de datos |
| `guard.go` | Impide conectar con direcciones internas ([seguridad](04-seguridad.md)) |
| `record.go` | Guarda el resultado, detecta cambios de estado, abre o cierra incidentes y emite eventos |

## Flujo de una revisión

1. El scheduler lanza `sites:check`.
2. El comando carga los sitios y los revisa en paralelo, con un máximo de 10 a la vez.
3. `record` guarda cada resultado.
4. Si el estado cambia, emite `SiteWentDown` o `SiteRecovered`.
5. El evento actualiza el panel y activa el listener que gestiona la alerta.

## Decisiones

1. **Panel y correo van separados.** El panel se pone rojo al primer fallo. Con el workflow (paso 6), el correo sale solo si el sitio sigue caído 2 minutos después.
2. **Un sitio caído es un resultado, no un error.** `task.Run` cancela las demás funciones cuando una falla. Si `task.Each` se comporta igual, devolver error por un sitio caído cortaría las otras revisiones.
3. **Sin revisiones solapadas.** `WithoutOverlapping()` y un timeout por sitio de unos 10 s. Con 100 sitios caídos y 10 a la vez, una ronda tardaría unos 100 s, así que algunas rondas se saltarán.
4. **El revisor solo emite eventos.** No sabe de correos ni de workflows: pasar del job (paso 4) al workflow (paso 6) solo cambia el listener.
5. **Un solo incidente abierto por sitio.** Índice único parcial en la base de datos y `workflow.StartOnce`.
6. **React con Inertia.** Se evaluó Astro y se descartó: obligaba a escribir endpoints JSON, login y manejo de errores en el cliente sin aportar nada al objetivo del proyecto.
