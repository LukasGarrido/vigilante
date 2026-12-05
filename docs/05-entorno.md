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

La aplicación queda en <http://localhost:5173> y la API en <http://localhost:8000>. El primer arranque tarda más: instala dependencias, crea `backend/.env` si falta y ejecuta las migraciones.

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
| `postgres` | Base de datos | ninguno |

`scheduler`, `reverb`, `mailpit` y `target` se añaden en sus [issues](https://github.com/LukasGarrido/vigilante/issues).

## Comandos

| Comando | Para qué |
|---|---|
| `docker compose exec backend laravel migrate` | Migraciones |
| `docker compose exec backend laravel list` | Ver los comandos disponibles |
| `docker compose exec backend go test ./...` | Pruebas del backend |
| `docker compose exec frontend npm install <paquete>` | Añadir una dependencia del frontend |
| `docker compose exec frontend npm run build` | Tipos y compilación del frontend |

No uses `laravel dev`: esperaba el frontend dentro del proyecto Go. Su trabajo lo hacen los servicios de compose.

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
