<div align="center">

# vigilante

**Vigilante de sitios web y servidores, con alertas en vivo**

Registras URLs y la app las revisa cada minuto: si una se cae, el panel cambia a rojo y te llega un correo. Un agente pequeño mide la salud de tu equipo y de tus servidores, y los **sistemas** juntan una máquina con sus sitios y sus procesos. Es un proyecto para experimentar con **Laravel Go** (beta).

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Laravel Go](https://img.shields.io/badge/Laravel_Go-v0.2.0_beta-FF2D20?logo=laravel&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white)
![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-4-06B6D4?logo=tailwindcss&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-18-4169E1?logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)
[![Licencia MIT](https://img.shields.io/badge/Licencia-MIT-yellow)](LICENSE)

[Guía de usuario](docs/guia-de-usuario.md) · [Arquitectura](docs/01-arquitectura.md) · [Datos](docs/02-datos.md) · [Alertas](docs/03-alertas.md) · [Seguridad](docs/04-seguridad.md) · [Entorno](docs/05-entorno.md)

</div>

![Vista general de vigilante, con datos de ejemplo: sitios, detalle de un sitio, dashboard de un servidor, lista de servidores, sistemas y aviso antes de borrar, en claro y oscuro](docs/img/layout.webp)

---

## Características

**Sitios**

- **Revisiones cada minuto:** 10 sitios a la vez. Un fallo momentáneo se confirma con un reintento antes de dar el sitio por caído.
- **Panel en vivo:** cada resultado llega sin recargar, con los caídos primero.
- **Alertas por correo:** si un sitio sigue caído 2 minutos, avisa, y vuelve a avisar cuando se recupera.
- **Historial y métricas:** las últimas 24 horas en tramos de media hora, disponibilidad de 24 horas y 7 días, tiempo caído y p95. Se puede ordenar por caídos, más lentos o menor disponibilidad.

**Equipo y servidores**

- **Agente:** un programa en Go que mide CPU, memoria y disco de la máquina donde corre y lo envía cada 30 segundos. Solo envía: no abre ningún puerto ni ejecuta órdenes.
- **Tu equipo y hasta 10 servidores:** cada uno con su clave, que solo se muestra una vez.
- **Dashboards:** vista general con el estado de todos, y por servidor un dashboard con rango de 1 hora a 7 días, cifras de ahora, gráficas con umbral y una franja de los tramos sin datos.
- **Alertas de máquinas:** un correo si deja de enviar datos o si su disco está casi lleno.

**Sistemas**

- **Agrupación:** un sistema junta una máquina y sitios que ya vigilas, y muestra la latencia de los sitios junto a la CPU y la memoria de la máquina en la misma gráfica.
- **Procesos vigilados:** con `-watch nginx,postgres` el agente mide si cada proceso está en marcha y lo que consume. Solo envía el nombre que le diste, nunca la línea de órdenes.

**En general**

- **Modo claro y oscuro:** sigue el tema del sistema y recuerda la elección.
- **Seguridad:** cada usuario ve solo lo suyo y las direcciones internas están bloqueadas, para que nadie use la app para sondear la red donde corre.

## Inicio rápido

Solo se necesita [Docker Desktop](https://www.docker.com/products/docker-desktop/).

```bash
git clone https://github.com/LukasGarrido/vigilante.git
cd vigilante
docker compose up -d --build
```

El panel queda en <http://localhost:5173>, donde puedes crear una cuenta. Los correos de prueba llegan a <http://localhost:8025>. Para el resto de comandos y cómo probar una caída, ver [Entorno](docs/05-entorno.md).

- **El agente corre fuera de Docker:** dentro mediría el contenedor. Cómo compilarlo y arrancarlo está en [Entorno](docs/05-entorno.md). Conectar un servidor real queda por probar.
- **Los correos no salen a internet:** se quedan en Mailpit. Para recibirlos de verdad hay que configurar un servidor de correo.
- **Solo vigila con el equipo encendido:** con Docker o el PC apagados no revisa nada, ni recupera después lo que se perdió.
- **No está listo para publicarse:** faltan el compose de producción y la configuración del proxy, y hay que decidir quién puede registrarse ([seguridad](docs/04-seguridad.md)).
- **Depende de una beta:** una actualización de Laravel Go puede obligar a cambiar código.

## Qué se quiere probar

| Función | Para qué |
|---|---|
| Goroutines | Revisar muchos sitios a la vez, con un límite |
| Tareas programadas | Disparar las revisiones cada minuto |
| Colas | Enviar alertas sin frenar las revisiones |
| Broadcasting | Actualizar el panel sin recargar |
| Workflows durables | Esperar, reintentar, avisar y avisar de nuevo al recuperarse |
| Un agente aparte | Medir máquinas sin abrir puertos en ellas |

## Estructura

| Carpeta | Contenido |
|---|---|
| `backend/` | API en Laravel Go, con PostgreSQL |
| `frontend/` | React + TypeScript + Vite + Tailwind |
| `agent/` | Agente en Go que mide una máquina y envía los datos |
| `docs/` | Documentación |

`backend/` y `frontend/` tienen sus dependencias y su `Dockerfile`, y se levantan con `compose.yaml`. El agente tiene su propio módulo de Go y se ejecuta fuera de Docker.

## Documentación

| Documento | Contenido |
|---|---|
| [Guía de usuario](docs/guia-de-usuario.md) | Cómo desplegar y cómo se usa |
| [Arquitectura](docs/01-arquitectura.md) | Procesos, carpetas y decisiones |
| [Datos](docs/02-datos.md) | Tablas y estados |
| [Alertas](docs/03-alertas.md) | Workflow de incidentes y correos |
| [Seguridad](docs/04-seguridad.md) | SSRF, acceso y claves de máquina |
| [Entorno](docs/05-entorno.md) | Requisitos, comandos y agente |

El plan de trabajo está en los [issues](https://github.com/LukasGarrido/vigilante/issues), uno por paso. Para agentes de código: [AGENTS.md](AGENTS.md).

## Licencia

Distribuido bajo la [licencia MIT](LICENSE).
