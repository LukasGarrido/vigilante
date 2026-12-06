# Arquitectura

## Stack

| Pieza | Elección |
|---|---|
| Backend | API JSON en Laravel Go (beta), Go 1.27 o superior |
| Frontend | React + TypeScript + Vite + Tailwind, proyecto independiente |
| Base de datos | PostgreSQL |
| Colas | driver `database` (sin Redis al empezar) |
| Tiempo real | Reverb en el backend; `laravel-echo` en el frontend |
| Correo en desarrollo | Mailpit, con un transporte SMTP propio (`mails/smtp.go`): Laravel Go v0.2.0 no lo trae |

## Procesos

```
 navegador ──▶ frontend ──HTTP y WebSocket──▶ backend, reverb
                (React)                          │
                                                 ▼
 scheduler ──cada minuto──▶ sites:check ──▶ PostgreSQL
                                 │               ▲
                                 └─encola──▶ worker (correos, broadcasts y workflows)

 worker ──eventos──▶ reverb ──▶ navegador
```

El navegador ve un solo origen: el frontend reenvía las peticiones al backend (Vite en desarrollo, nginx en producción). Así no hace falta CORS y el login puede usar cookies.

| Servicio | Qué hace | Estado |
|---|---|---|
| `frontend` | Sirve React y reenvía al backend | Creado |
| `backend` | API | Creado |
| `worker` | Cola: correos, broadcasts y workflows | Creado |
| `postgres` | Datos, cola y estado de los workflows | Creado |
| `scheduler` | Dispara `sites:check` cada minuto y la limpieza diaria | Creado |
| `mailpit` | Recibe los correos de desarrollo | Creado |
| `reverb` | Mantiene los WebSockets | Creado |
| `target` | Sitio de prueba que se apaga y enciende | Creado |

## Comunicación entre frontend y backend

Solo se hablan por HTTP y WebSockets. No comparten código ni dependencias.

| Ruta | Destino | Estado |
|---|---|---|
| `/api/*` | `backend` | Reenviada |
| `/broadcasting/*` | `backend`, para autorizar canales | Reenviada |
| `/app/*` (WebSocket) | `reverb` | Reenviada |
| El resto | React | |

### API

| Método y ruta | Qué hace | Con sesión |
|---|---|---|
| `GET /api/session` | Usuario actual (o nulo), si hay registro y la clave pública de Reverb | No |
| `POST /api/session`, `DELETE /api/session` | Entrar y salir | Solo salir |
| `POST /api/users` | Registro, si `ALLOW_REGISTRATION=true` | No |
| `GET`, `POST /api/sites` | Listar y crear | Sí |
| `PUT`, `DELETE /api/sites/{id}` | Editar y borrar | Sí |
| `GET /api/history` | Últimas 24 horas, caídas recientes y métricas de cada sitio del usuario | Sí |
| `GET /api/machines` | El equipo y los servidores del usuario, con su estado, la última medición y 24 horas en tramos de 5 minutos | Sí |
| `GET /api/machines/{id}?range=` | Una máquina del usuario en un rango: `1h`, `6h`, `24h` (por defecto) o `7d`. Rango desconocido responde 422 y una máquina ajena, 404 | Sí |
| `GET`, `POST`, `DELETE /api/computer` | Ver, conectar y desconectar el equipo del usuario | Sí |
| `POST /api/servers`, `DELETE /api/servers/{id}` | Conectar y desconectar un servidor (hasta 10) | Sí |
| `POST /api/computer/key`, `POST /api/servers/{id}/key` | Crear una clave nueva; la anterior deja de valer | Sí |
| `GET`, `POST /api/systems` | Listar y crear sistemas. Cada uno lleva `name`, `machine_id` (opcional) y `site_ids` | Sí |
| `PUT`, `DELETE /api/systems/{id}` | Editar y borrar. Borrar un sistema no borra sus sitios ni su máquina | Sí |
| `POST /api/agent/metrics` | Lo que envía el agente, con los procesos que vigila (`processes`, opcional: hasta 10 nombres simples). Se identifica con su clave (`Authorization: Bearer`), no con sesión | No |

Un sistema agrupa una máquina y sitios del usuario (hasta 20 sistemas). Una máquina o un sitio ajeno responde 422 y un sistema ajeno, 404. Un sitio pertenece a un solo sistema: al añadirlo a otro, pasa a este.

La clave de una máquina solo aparece en la respuesta que la crea (al conectarla o al crear una nueva). Un servidor ajeno responde 404.

Los errores de validación responden 422 con `errors` por campo. Para escribir, el frontend devuelve la cookie `XSRF-TOKEN` en la cabecera `X-XSRF-TOKEN`.

El reenvío se define en dos sitios que deben coincidir: `frontend/vite.config.ts` (desarrollo) y `frontend/nginx.conf` (producción).

Los tipos de las respuestas se escriben a mano en cada lado. Un cambio en el JSON del backend obliga a revisar el frontend.

## Estructura de carpetas

```
backend/                Laravel Go
  bootstrap/app.go
  routes/               web.go, api.go, channels.go
  handlers/             sites, history, sessions, registrations, computer, computerkeys, servers, serverkeys, fleet, systems, agent: responden JSON
  models/               user.go, site.go, check.go, incident.go, machine.go, system.go
  machines/             claves de máquina, métricas recibidas y su resumen
  systems/              agrupar una máquina y sitios en un sistema
  monitor/              revisa y registra (ver abajo)
  commands/             check_sites.go, schedule.go
  events/               caída, recuperación, descarte y revisión
  listeners/            reaccionan a esos eventos
  workflows/            incident.go, resend.go
  mails/                site_down.go, site_recovered.go
  policies/             cada usuario ve solo sus sitios
  database/             migrations/
  tests/                feature/
frontend/               React
  vite.config.ts        proxy de desarrollo
  nginx.conf            proxy y archivos en producción
  src/
    main.tsx, App.tsx   entrada de la aplicación
    pages/              login y panel
    features/           auth y sites: componentes, llamadas a la API y tiempo real
    components/         piezas compartidas: botones, campos, armazón y tema
agent/                  Programa en Go que mide una máquina y envía los datos (su propio go.mod)
docs/
compose.yaml
```

## Responsabilidades de `monitor/`

| Archivo | Responsabilidad |
|---|---|
| `probe.go` | Hace una revisión y devuelve el resultado. No toca la base de datos |
| `guard.go` | Impide conectar con direcciones internas ([seguridad](04-seguridad.md)) |
| `check_all.go` | Revisa y registra varios sitios, 10 a la vez |
| `record.go` | Guarda el resultado y detecta cambios de estado |
| `incident.go` | Abre o cierra incidentes y emite eventos |
| `edit.go`, `discard.go` | Edita o borra sitios y descarta sus incidentes |
| `client.go` | Arma el cliente protegido según la configuración |
| `prune.go` | Borra las revisiones antiguas |
| `history.go` | Resume las últimas 24 horas y las caídas recientes |
| `metrics.go` | Disponibilidad, cobertura, caídas de 7 días y p95 |

## Flujo de una revisión

1. El scheduler lanza `sites:check`.
2. El comando carga los sitios y los revisa en paralelo, con un máximo de 10 a la vez.
3. `record` guarda cada resultado.
4. Si el estado cambia, emite `SiteWentDown` o `SiteRecovered`.
5. Los listeners de esos eventos gestionan la alerta.
6. Cada revisión emite además `SiteChecked`, que llega por Reverb al canal privado `users.{id}` del dueño.

## Decisiones

1. **Panel y correo van separados.** El panel se pone rojo cuando un fallo se confirma con el reintento (punto 4). El correo sale solo si el sitio sigue caído 2 minutos después.
2. **Un sitio caído es un resultado, no un error.** `task.Map` y `task.Each` cancelan el resto al primer error (comprobado en v0.2.0). Por eso ni un sitio caído ni un fallo al guardar uno devuelven error a `task.Map`: los fallos de guardado se juntan y se informan al final.
3. **Sin revisiones solapadas.** `WithoutOverlapping()` y un timeout por sitio de unos 10 s. Con 100 sitios caídos y 10 a la vez, una ronda tardaría más de 100 s, así que algunas rondas se saltarán.
4. **Un fallo se confirma antes de contar.** Si una revisión falla por algo que suele ser momentáneo (timeout, conexión perdida, error de DNS o respuesta 5xx), `ProbeConfirmed` la repite una vez tras 2 s y solo cuenta la segunda: un sitio está caído si falla dos veces seguidas. Un 4xx, una dirección bloqueada o una URL inválida son respuestas, no tropiezos, y no se repiten. Con un sitio realmente caído, el peor caso por sitio sube a unos 22 s (dos timeouts y la espera).
5. **El revisor solo emite eventos.** No sabe de correos ni de workflows: pasar del job (paso 4) al workflow (paso 6) solo cambió los listeners ([alertas](03-alertas.md)).
6. **Un solo incidente abierto por sitio.** Índice único parcial en la base de datos y `workflow.StartOnce`.
7. **API y React separados.** Cada lado tiene sus dependencias y su imagen. Se dejó Inertia, que viene con el framework, para ganar orden e independencia; a cambio hay que escribir a mano los endpoints JSON, el login y el manejo de errores en React.
8. **Sesión y `routes/api.go`.** En Laravel Go, `api.go` no guarda estado. Las rutas con login irán en `web.go` (sesión y CSRF), bajo el prefijo `/api` para que el proxy las reenvíe. El framework no trae rutas de login ni de registro: se escribieron en `handlers/`.

## Panel

- **Historial.** `GET /api/history` devuelve, por sitio, 48 tramos de media hora y las 5 últimas caídas. La base de datos suma las revisiones. El frontend lo vuelve a pedir tras las revisiones que llegan en vivo.
- **Métricas.** Van en la misma respuesta, en `metrics`:

  | Dato | Cómo se calcula |
  |---|---|
  | Disponibilidad (24 h y 7 d) | Revisiones con código 2xx o 3xx sobre las hechas |
  | Cobertura | Revisiones hechas sobre una por minuto en todo el periodo. Por debajo del 95 %, el panel dice que es parcial |
  | Caídas y tiempo caído (7 d) | Incidentes no descartados, incluidos los breves; solo cuenta lo que cae dentro de los 7 días |
  | p95 (24 h) | Tiempo que no superó el 95 % de las respuestas |
  | Sin caídas desde | Fin de la última caída o, si no hubo, alta del sitio. Vacío si está caído o sin revisar |

  Límites: un incidente abierto sigue sumando tiempo caído aunque no se haya revisado (contenedores apagados). Al cambiar la URL se borran las revisiones de la anterior; las caídas que ya se habían avisado por completo siguen en la lista y en la cuenta de 7 días.
- **Orden.** La lista se puede ordenar por caídos primero, más lentos (media de 24 horas) o menor disponibilidad (24 horas); los sitios sin datos van al final. La caja "Respuesta" nombra al más lento.
- **Confirmaciones.** Borrar un sitio y guardar cambios en uno piden confirmación en un modal (`components/ConfirmDialog.tsx`, sobre el `<dialog>` nativo). El foco empieza en "Cancelar" y Escape lo cierra. Cambiar la URL avisa de que se borran las revisiones anteriores; un cambio solo de nombre no; sin cambios no pregunta.
- **Estilo.** Los colores son variables CSS en `frontend/src/index.css`, con tema claro y oscuro. Manda lo elegido con el botón de tema (se guarda en el navegador) y, si no, el sistema. El tema guardado se aplica antes de pintar con `frontend/public/theme.js`.
- **Perfil.** Al iniciar sesión o crear la cuenta se abre `/profile`: nombre, correo, desde cuándo existe la cuenta y un resumen (sitios en línea, máquinas en línea, sistemas en orden) con lo que requiere atención; cada tarjeta lleva a su módulo. No está en el menú: se vuelve a él pulsando el nombre abajo en la barra lateral. Al recargar con la sesión abierta no redirige: la página se queda donde estaba. Usa los endpoints que ya existen (`/api/sites`, `/api/machines`, `/api/systems`) y el usuario de `/api/session`, sin cambios en el backend.
- **Secciones.** El menú lateral tiene "Sitios" (`/`), "Tu equipo" (`/computer`), "Tus servidores" (`/servers`) y "Sistemas" (`/systems`, [issue 22](https://github.com/LukasGarrido/vigilante/issues/22)). No hay router: `components/sections.ts` define las direcciones y el servidor abierto en su dashboard es estado de la pantalla.
- **Sistemas.** Un sistema junta una máquina y sitios (formulario con nombre, máquina y casillas de sitios). Cada tarjeta muestra si todo está en orden o cuántos sitios están caídos o procesos detenidos, la máquina con su CPU, memoria y disco, y al abrirla los sitios, los procesos vigilados (en marcha o detenido, con CPU y memoria; si la máquina no responde se muestran "sin datos") y una gráfica que pone la latencia media de los sitios (24 h, medias horas) junto a la CPU y la memoria de la máquina (24 h, tramos de 5 minutos; la memoria va a rayas) sobre el mismo eje de tiempo. Editar y borrar piden confirmación; borrar solo deshace la agrupación.
- **Dashboard de servidores.** "Tus servidores" abre con una vista general (en línea, CPU media, disco más lleno) y una tarjeta por servidor. Al pulsar una se abre su dashboard: selector de rango, cifras de ahora, resumen del rango (CPU media y pico, pico de memoria, tiempo sin datos), una franja con los tramos que enviaron datos y las gráficas con una línea roja en el 90 %. El rango decide el tamaño de los tramos, para que cada gráfica tenga entre 60 y 290 puntos:

  | Rango | Tramos |
  |---|---|
  | 1 h | 60 de 1 minuto |
  | 6 h | 72 de 5 minutos |
  | 24 h | 288 de 5 minutos |
  | 7 d | 168 de 1 hora |

  La base de datos promedia los reportes de cada tramo; el resumen del rango se calcula en el navegador con esos mismos tramos.
- **Entrada.** Una tarjeta centrada en dos columnas: la marca sobre la banda oscura y el formulario al lado. En pantallas angostas la banda queda arriba, solo con la marca.
- **Efectos.** El tema nuevo se abre en círculo desde su botón (icono de sol o luna, también en la pantalla de entrada); la barra lateral se oculta con una transición y en pantallas angostas queda tras el botón "Menú"; los botones y campos cambian con suavidad. Con "reducir movimiento" activado no hay animaciones.
- **Esperas.** En las acciones de la persona (guardar, borrar, entrar) aparece una barra fina a los 150 ms, el contenido se atenúa a los 500 ms y a los 3 s sale un aviso. Las lecturas automáticas no avisan.
- **Fuentes.** Outfit y Syne (licencia OFL) vienen de los paquetes `@fontsource-variable` y las sirve el propio frontend.
