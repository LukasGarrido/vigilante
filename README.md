# vigilante

Vigilante de sitios web con alertas en vivo. Registras URLs, la app las revisa cada minuto y, si una se cae, el panel cambia a rojo y te llega un correo.

Es un proyecto para experimentar con **Laravel Go** (beta).

## Estado

Los 6 pasos del plan están implementados: revisión de sitios, panel en vivo y alertas por correo.

## Arrancar

Solo necesitas Docker Desktop.

```powershell
docker compose up -d --build
```

Abre <http://localhost:5173>. Más detalles en [Entorno](docs/05-entorno.md).

## Qué se quiere probar

| Función | Para qué |
|---|---|
| Goroutines | Revisar muchos sitios a la vez, con un límite |
| Tareas programadas | Disparar las revisiones cada minuto |
| Colas | Enviar alertas sin frenar las revisiones |
| Broadcasting | Actualizar el panel sin recargar |
| Workflows durables | Esperar, reintentar, avisar y avisar de nuevo al recuperarse |

## Stack

| Carpeta | Contenido |
|---|---|
| `backend/` | API en Laravel Go, con PostgreSQL |
| `frontend/` | React + TypeScript + Vite + Tailwind |
| `docs/` | Documentación |

Cada lado tiene sus dependencias y su `Dockerfile`. Todo se levanta con `compose.yaml`.

## Documentación

| # | Documento | Contenido |
|---|---|---|
| 1 | [Arquitectura](docs/01-arquitectura.md) | Procesos, carpetas y decisiones |
| 2 | [Datos](docs/02-datos.md) | Tablas y estados |
| 3 | [Alertas](docs/03-alertas.md) | Workflow de incidentes y correos |
| 4 | [Seguridad](docs/04-seguridad.md) | SSRF y acceso |
| 5 | [Entorno](docs/05-entorno.md) | Requisitos y comandos |

El plan de trabajo está en los [issues](https://github.com/LukasGarrido/vigilante/issues), uno por paso.

Para agentes de código: [AGENTS.md](AGENTS.md).

## Licencia

Ver [LICENSE](LICENSE).
