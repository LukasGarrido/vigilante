# Entorno de desarrollo

## Requisitos

- Go 1.27 o superior
- Node.js LTS
- Git
- Docker
- CLI de Laravel

## Instalar el CLI (Windows)

```powershell
powershell -ExecutionPolicy Bypass -c "irm https://laravel.com/install.ps1 | iex"
```

Se instala en `~/.laravel/bin`. Herd o el instalador antiguo de Composer pueden taparlo en el `PATH`.

## Cómo trabajar

La infraestructura (`postgres`, `mailpit`, `target`) va en Docker y la aplicación se ejecuta en la máquina. El compose completo, con `web`, `worker`, `scheduler` y `reverb`, se va armando según avanzan los [issues](https://github.com/LukasGarrido/vigilante/issues).

## Comandos

Disponibles una vez creado el proyecto (paso 0).

| Comando | Para qué |
|---|---|
| `laravel dev` | App, worker de cola y Vite, en `http://127.0.0.1:8000` |
| `laravel migrate` | Migraciones |
| `laravel schedule:work` | Scheduler en local |
| `laravel reverb:start` | WebSockets |
| `laravel queue:work` | Worker suelto |
| `go test ./...` | Pruebas |
| `npm run build` | Compilar el frontend |
| `go build -o app .` | Compilar el binario |

## Notas de despliegue

El binario no lo contiene todo: `public/` y `storage/` van junto a él (y `bootstrap/ssr/` si se usa SSR). No se encontró documentación sobre Docker en las páginas consultadas, así que el `Dockerfile` es propio.
