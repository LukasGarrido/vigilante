# vigilante

Vigilante de sitios web con alertas en vivo. Registras URLs, la app las revisa cada minuto y, si una se cae, el panel cambia a rojo y te llega un correo.

Es un proyecto para experimentar con **Laravel Go** (beta).

## Estado

En diseño. Todavía no hay código: el siguiente paso es el [paso 0 del plan](docs/06-plan.md#paso-0-crear-el-proyecto).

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

| # | Documento | Contenido |
|---|---|---|
| 1 | [Arquitectura](docs/01-arquitectura.md) | Procesos, carpetas y decisiones |
| 2 | [Datos](docs/02-datos.md) | Tablas y estados |
| 3 | [Alertas](docs/03-alertas.md) | Job y workflow de incidentes |
| 4 | [Seguridad](docs/04-seguridad.md) | SSRF y acceso |
| 5 | [Entorno](docs/05-entorno.md) | Requisitos y comandos |
| 6 | [Plan](docs/06-plan.md) | Pasos y criterios de cierre |
| 7 | [Referencias](docs/07-referencias.md) | Documentación oficial y pendientes |

Para agentes de código: [AGENTS.md](AGENTS.md).

## Licencia

Ver [LICENSE](LICENSE).
