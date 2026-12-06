# vigilante

Vigilante de sitios web con alertas en vivo. Registras URLs, la app las revisa cada minuto y, si una se cae, el panel cambia a rojo y te llega un correo.

Es un proyecto para experimentar con **Laravel Go** (beta).

## Estado

Los pasos 1 a 8 del plan están implementados. El sistema funciona completo en el entorno de desarrollo.

### Lo que hace hoy

- Permite registrarse, entrar y guardar URLs; cada usuario ve solo las suyas.
- Revisa los sitios cada minuto, 10 a la vez.
- Actualiza el panel en vivo, sin recargar.
- Muestra las últimas 24 horas de cada sitio, sus tiempos de respuesta y sus caídas recientes.
- Calcula la disponibilidad de 24 horas y 7 días, el tiempo caído y el p95, y avisa cuando el periodo se vigiló solo en parte.
- Si un sitio sigue caído 2 minutos, envía un correo, y otro cuando se recupera.
- Bloquea las direcciones internas, para que nadie use la app para sondear la red donde corre.

### Lo que todavía no

- **Los correos no salen a internet:** se quedan en Mailpit (<http://localhost:8025>). Para recibirlos de verdad hay que configurar un servidor de correo.
- **Solo vigila con el equipo encendido:** con Docker o el PC apagados no revisa nada, ni recupera después lo que se perdió.
- **No está listo para publicarse:** faltan el compose de producción y la configuración del proxy, y hay que decidir quién puede registrarse ([seguridad](docs/04-seguridad.md)).
- **Depende de una beta:** usa Laravel Go v0.2.0, así que una actualización puede obligar a cambiar código.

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
