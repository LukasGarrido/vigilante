# Entorno de desarrollo

Todo se ejecuta en Docker. Go, Node y el CLI de Laravel van dentro de la imagen de desarrollo.

## Requisitos

- Docker Desktop
- Git

Tener Go y Node en la máquina es opcional: solo sirve para el autocompletado del editor.

## Arrancar

```powershell
docker compose up -d --build
```

La aplicación queda en <http://localhost:5173> y la API en <http://localhost:8000>. El primer arranque tarda más: instala dependencias, crea `backend/.env` si falta, genera las claves y ejecuta las migraciones.

```powershell
docker compose logs -f
```

```powershell
docker compose down
```

Los datos de PostgreSQL se conservan al apagar. `docker compose down -v` los borra.

## Servicios

| Servicio | Qué hace | Puertos (solo en la máquina) |
|---|---|---|
| `frontend` | Vite | 5173 |
| `backend` | Migraciones y servidor | 8000 |
| `worker` | Worker de cola | ninguno |
| `scheduler` | Ejecuta las tareas programadas | ninguno |
| `postgres` | Base de datos | ninguno |
| `target` | Sitio de prueba (nginx) | ninguno |
| `mailpit` | Bandeja de correos de desarrollo | 8025 |
| `reverb` | WebSockets (se llega a través del frontend) | ninguno |

El panel está en <http://localhost:5173>. Con los datos de `db:seed` se entra con el usuario definido en `backend/database/seeders/seeders.go`.

## Configuración

| Variable | Dónde se define | Para qué |
|---|---|---|
| `APP_KEY` | `backend/.env` | Cifrado. Se genera en el primer arranque |
| `APP_URL` | `compose.yaml` | Dirección que ve el navegador |
| `DATABASE_URL` | `compose.yaml` | Conexión a PostgreSQL |
| `BACKEND_URL` | `compose.yaml` | A dónde reenvía Vite |
| `VITE_USE_POLLING` | `compose.yaml` | Detectar cambios por sondeo |
| `MONITOR_ALLOWED_HOSTS` | `compose.yaml` | Excepciones internas `host:puerto`. Prohibidas en producción |
| `MAIL_MAILER`, `MAIL_HOST`, `MAIL_PORT` | `compose.yaml` | Envío SMTP a Mailpit. `MAIL_USERNAME` y `MAIL_PASSWORD` si el servidor pide acceso |
| `BROADCAST_CONNECTION`, `REVERB_HOST`, `REVERB_PORT` | `compose.yaml` | Conexión con Reverb |
| `REVERB_APP_ID`, `REVERB_APP_KEY`, `REVERB_APP_SECRET` | `backend/.env` | Credenciales de Reverb. Se generan en el primer arranque |
| `REVERB_URL` | `compose.yaml` | A dónde reenvía Vite el WebSocket |
| `ALLOW_REGISTRATION`, `MAX_SITES_PER_USER` | `compose.yaml`, `backend/.env` | Registro y límite de sitios |
| `MONITOR_TIMEOUT` | `backend/.env` | Segundos por revisión (10 por defecto) |

Lo que define `compose.yaml` tiene prioridad sobre `backend/.env`. `backend/.env.example` lista el resto de opciones.

## Comandos

| Comando | Para qué |
|---|---|
| `docker compose exec backend laravel migrate` | Migraciones |
| `docker compose exec backend laravel list` | Ver los comandos disponibles |
| `docker compose exec backend go test ./...` | Pruebas del backend |
| `docker compose exec backend go vet ./...` | Análisis estático de Go |
| `docker compose exec backend gofmt -l .` | Archivos Go sin formatear |
| `docker compose logs -f worker` | Ver los trabajos de la cola |
| `docker compose exec frontend npm install <paquete>` | Añadir una dependencia del frontend |
| `docker compose exec frontend npm run build` | Tipos y compilación del frontend |

Tras una migración que cambia columnas, reinicia `backend`, `worker` y `scheduler` (`docker compose restart backend worker scheduler`): sus conexiones recuerdan la forma anterior de la tabla y fallan con "cached plan must not change result type".

No uses `laravel dev`: esperaba el frontend dentro del proyecto Go. Su trabajo lo hacen los servicios de compose.

## Probar una caída

```powershell
docker compose exec backend laravel db:seed
```

```powershell
docker compose stop target
```

```powershell
docker compose exec backend laravel sites:check
```

El sitio `Target` debe salir `down`. Con `docker compose start target` vuelve a `up`.

El correo "caído" sale si el sitio sigue sin responder 2 minutos después, y el de "recuperado" cuando vuelve. Aparecen en Mailpit: <http://localhost:8025>. Una caída más corta no envía nada.

```powershell
docker compose exec backend laravel workflow:list
```

## Agente de tu equipo

El agente mide la máquina donde corre, así que se ejecuta **fuera de Docker** (dentro mediría el contenedor). Tiene su propio módulo en `agent/` y se compila con Docker, sin instalar Go:

```powershell
docker run --rm -v "${PWD}/agent:/src" -w /src golang:1.27-trixie sh -c 'GOOS=windows CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/vigilante-agent.exe . && GOOS=linux CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/vigilante-agent-linux .'
```

En el panel, **Tu equipo** → *Crear clave*. Luego, en PowerShell:

```powershell
$env:VIGILANTE_KEY = '<la clave>'
.\agent\dist\vigilante-agent.exe -url http://localhost:5173
```

`-once` mide y muestra los datos sin enviarlos; `-every` cambia el intervalo (30 s por defecto). Fuera de este equipo, `-url` debe ser `https`.

`-watch nginx,postgres` (o `VIGILANTE_WATCH`) vigila procesos por nombre: el agente envía si están en marcha, cuántos son, su CPU y su memoria. Solo se admiten nombres (letras, números, punto, guion y guion bajo; hasta 10), nunca rutas ni argumentos, y el agente solo envía el nombre que le diste, no la línea de órdenes ni el usuario del proceso. En Windows se ignora el `.exe`. Se ve en la tarjeta del sistema que use esa máquina.

## Tareas programadas

Definidas en `backend/commands/schedule.go`:

| Tarea | Cuándo (UTC) | Qué hace |
|---|---|---|
| `sites:check` | Cada minuto, sin solaparse | Revisa los sitios |
| `resend-alerts` | Cada minuto, sin solaparse | Reenvía los avisos de incidentes que quedaron pendientes |
| `prune-checks` | A las 00:00 | Borra revisiones de más de 7 días |
| `machine-alerts` | Cada minuto, sin solaparse | Avisa de máquinas que dejaron de enviar datos o con el disco casi lleno |
| `prune-metrics` | A las 00:00 | Borra métricas de máquinas de más de 7 días |
| `workflow:recover` | Cada 5 minutos | Despierta workflows que se quedaron sin su aviso en la cola |
| `workflow:prune` | A las 00:00 | Borra ejecuciones terminadas hace más de 24 horas |

Una ejecución perdida con los contenedores apagados no se recupera.

```powershell
docker compose exec backend laravel schedule:list
```

## Recarga al guardar

Los volúmenes montados desde Windows no avisan de los cambios, así que Air (`backend/.air.toml`) y Vite los buscan por sondeo.

`node_modules` vive en un volumen de Docker. Para que el editor tenga los tipos, ejecuta `npm ci` dentro de `frontend/` también en la máquina.

## Producción

```powershell
docker build -t vigilante-backend ./backend
```

```powershell
docker build -t vigilante-frontend ./frontend
```

- El backend necesita `APP_KEY`, `APP_URL` y `DATABASE_URL`. Las migraciones se ejecutan aparte (`migrate --force`).
- `APP_URL` es la dirección pública del frontend. Con otro host, el backend responde 400.
- El nginx del frontend espera encontrar el backend como `backend:8000`.
- El backend ve las peticiones a través de nginx: antes de publicar hay que declarar ese proxy como de confianza.

No hay todavía un compose de producción.
