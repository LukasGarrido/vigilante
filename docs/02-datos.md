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
| `system_id` | Sistema al que pertenece, si tiene. Pasa a nulo al borrar el sistema |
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

## `machines`

Un equipo o servidor que envía sus métricas con el agente. Cada usuario tiene como mucho un `computer` y hasta 10 `server`.

| Campo | Notas |
|---|---|
| `id` | |
| `user_id` | Dueño. Se borra junto con el usuario |
| `kind` | `computer` o `server` |
| `name` | |
| `key_hash` | SHA-256 de la clave del agente, única. La clave no se guarda |
| `key_prefix` | Primeros caracteres de la clave, para reconocerla |
| `hostname`, `platform`, `cores` | Los envía el agente |
| `last_seen_at` | Último reporte recibido |
| `offline_alerted_at`, `disk_alerted_at` | Cuándo se avisó de que dejó de enviar datos o de que el disco está casi lleno. Nulos cuando ya no ocurre. Ver [Alertas](03-alertas.md) |

Índice único parcial: `user_id` donde `kind = 'computer'`.

## `systems`

Agrupa una máquina y sitios del usuario. Hasta 20 por usuario.

| Campo | Notas |
|---|---|
| `id` | |
| `user_id` | Dueño. Se borra junto con el usuario |
| `name` | |
| `machine_id` | Máquina del sistema, opcional. Pasa a nulo al borrar la máquina |
| `created_at`, `updated_at` | |

Los sitios del sistema son los que tienen su `id` en `sites.system_id`.

## `machine_processes`

La última lectura de cada proceso que el dueño vigila en una máquina (`-watch` del agente). No guarda historial: cada reporte reemplaza las filas anteriores, así que la tabla no crece y no necesita poda.

| Campo | Notas |
|---|---|
| `id` | |
| `machine_id` | Se borra junto con la máquina |
| `name` | El nombre que dio el dueño, solo letras, números, punto, guion y guion bajo. Único por máquina |
| `running`, `count` | Si está en marcha y cuántos procesos con ese nombre hay |
| `cpu_percent`, `memory_used` | Suma de esos procesos; la CPU va de 0 a 100 sobre el total de la máquina |
| `recorded_at` | Hora del servidor |

## `machine_metrics`

Una fila por reporte del agente (cada 30 segundos). Una tarea diaria borra las de más de 7 días.

| Campo | Notas |
|---|---|
| `id` | |
| `machine_id` | Se borra junto con la máquina |
| `cpu_percent` | De 0 a 100 |
| `memory_used`, `memory_total` | Bytes |
| `disk_used`, `disk_total` | Bytes, del disco del sistema |
| `uptime_seconds` | |
| `recorded_at` | La hora del servidor, no la de la máquina. Índice `(machine_id, recorded_at)` |

## Estados

| De | A | Qué ocurre |
|---|---|---|
| `unknown` | `up` | Solo se actualiza el estado |
| `unknown` o `up` | `down` | Abre un incidente y emite `SiteWentDown` |
| `down` | `up` | Cierra el incidente y emite `SiteRecovered` |
| igual | igual | Solo se guarda la revisión |

Un sitio está `up` si responde con un código 2xx o 3xx (propuesta inicial).

El cambio de estado y la apertura o cierre del incidente van en la misma transacción. Los eventos se emiten después de confirmarla.
