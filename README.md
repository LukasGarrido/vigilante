# vigilante

Vigilante de sitios web con alertas en vivo. Registras URLs, la app las revisa cada minuto y, si una se cae, el panel cambia a rojo y te llega un correo.

Es un proyecto para experimentar con **Laravel Go** (beta).

## Estado

En diseño. Todavía no hay código: el siguiente paso es el [paso 0 del plan](docs/plan.md#paso-0-crear-el-proyecto).

## Qué se quiere probar

| Función | Para qué |
|---|---|
| Goroutines | Revisar muchos sitios a la vez, con un límite |
| Tareas programadas | Disparar las revisiones cada minuto |
| Colas | Enviar alertas sin frenar las revisiones |
| Broadcasting | Actualizar el panel sin recargar |
| Workflows durables | Esperar, reintentar, avisar y avisar de nuevo al recuperarse |

## Stack

Laravel Go · Inertia + React + TypeScript · Tailwind · PostgreSQL · Docker

## Documentación

| Documento | Contenido |
|---|---|
| [Arquitectura](docs/arquitectura.md) | Procesos, carpetas y decisiones |
| [Datos](docs/datos.md) | Tablas y estados |
| [Alertas](docs/alertas.md) | Job y workflow de incidentes |
| [Seguridad](docs/seguridad.md) | SSRF y acceso |
| [Plan](docs/plan.md) | Pasos y criterios de cierre |
| [Entorno](docs/entorno.md) | Requisitos y comandos |
| [Referencias](docs/referencias.md) | Documentación oficial y pendientes |

Para agentes de código: [AGENTS.md](AGENTS.md).

## Licencia

Ver [LICENSE](LICENSE).
