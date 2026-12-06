# Datos

Las migraciones viven en `backend/database/migrations/` y los modelos en `backend/models/`. El frontend no accede a la base de datos: recibe estos datos por la API.

Las tablas `users` y `sessions` vienen con el proyecto. Las de colas y workflows las gestiona el framework.

## `sites`

Estado actual de cada sitio registrado.

| Campo | Notas |
|---|---|
| `id` | |
| `user_id` | Dueño del sitio |
| `name` | |
| `url` | Solo `http` o `https` |
| `status` | `unknown`, `up` o `down`. Empieza en `unknown` |
| `last_checked_at` | Nulo hasta la primera revisión |
| `last_status_code` | Nulo si no hubo respuesta |
| `last_response_ms` | |
| `created_at`, `updated_at` | |

## `checks`

Historial de revisiones. Una tarea diaria borra las de más de 7 días. Al cambiar la URL de un sitio se borran todas las suyas.

| Campo | Notas |
|---|---|
| `id` | |
| `site_id` | Se borra junto con el sitio |
| `status_code` | Nulo si no hubo respuesta |
| `response_ms` | |
| `error` | Timeout, DNS, conexión rechazada, IP bloqueada |
| `checked_at` | Índice `(site_id, checked_at)` |

## `incidents`

Una fila por caída.

| Campo | Notas |
|---|---|
| `id` | |
| `site_id` | |
| `started_at` | Primer fallo |
| `confirmed_at` | Sigue caído tras la espera. Nulo si fue pasajero |
| `resolved_at` | Nulo mientras está abierto |
| `reason` | Error o código del primer fallo |
| `down_alerted_at` | Cuándo se envió el correo "caído" |
| `recovery_alerted_at` | Cuándo se envió el correo "recuperado" |
| `discarded_at` | El sitio se borró o cambió de URL: ya no se avisa |

Índice único parcial: `site_id` donde `resolved_at IS NULL`.

Las tres últimas columnas se explican en [Alertas](03-alertas.md). Al borrar un sitio, sus incidentes se borran con él.

## Estados

| De | A | Qué ocurre |
|---|---|---|
| `unknown` | `up` | Solo se actualiza el estado |
| `unknown` o `up` | `down` | Abre un incidente y emite `SiteWentDown` |
| `down` | `up` | Cierra el incidente y emite `SiteRecovered` |
| igual | igual | Solo se guarda la revisión |

Un sitio está `up` si responde con un código 2xx o 3xx (propuesta inicial).

El cambio de estado y la apertura o cierre del incidente van en la misma transacción. Los eventos se emiten después de confirmarla.
