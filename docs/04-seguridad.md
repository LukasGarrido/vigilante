# Seguridad

La aplicación hace peticiones a URLs que escriben los usuarios. Sin protección, serviría para sondear la red interna (SSRF).

## Bloqueo de direcciones internas

- Validar la **IP en el momento de conectar** (`net.Dialer.Control`), no solo la URL al registrarla. Así se cubren redirecciones y cambios de DNS.
- Rechazar loopback, redes privadas, link-local (incluye los metadatos de la nube), direcciones sin especificar y multicast, en IPv4 e IPv6.
- No usar el proxy del entorno en el cliente de revisión.
- Aceptar solo `http` y `https`, sin credenciales en la URL.
- Limitar redirecciones, tiempo total y bytes leídos de la respuesta.

## Excepción para desarrollo

El contenedor `target` está en la red interna. Se permite con una lista explícita en una variable de entorno, vacía por defecto y rechazada en producción.

## Acceso

- Cada usuario ve y modifica solo sus sitios (`policies/`).
- Los canales de broadcasting son privados y se autorizan por usuario.
- El permiso del canal se comprueba solo al suscribirse. Al entrar o salir, el frontend avisa a las demás pestañas para que cierren su conexión. No alcanza a otros navegadores o dispositivos.
- Registro cerrado por defecto (`ALLOW_REGISTRATION`; compose lo abre en desarrollo) y máximo de sitios por usuario (`MAX_SITES_PER_USER`, 20).
- Solo los intentos fallidos de login cuentan para el límite de 5 por minuto.
- En el registro cuentan todos los intentos, también los correctos: 5 por minuto y por IP. El error de correo repetido sigue revelando qué correos tienen cuenta; el límite solo frena la búsqueda masiva.
- Un sitio ajeno responde 404, para no revelar que existe.
- Registrar una dirección interna no se rechaza: se bloquea al conectar y el sitio aparece caído.

## Agente y claves de máquina

- El agente envía y vigilante recibe: no se abre ningún puerto en la máquina vigilada. El agente no recibe ni ejecuta órdenes.
- Cada equipo tiene su clave (`vgl_` y 64 caracteres aleatorios). Solo se guarda su hash SHA-256; la clave se muestra una vez, al crearla.
- Crear una clave nueva anula la anterior al instante. Desconectar el equipo borra la máquina y sus datos.
- `POST /api/agent/metrics` limita a 30 reportes por minuto y valida los rangos. La máquina sale de la clave, nunca del cuerpo, y la hora es la del servidor.
- Cada usuario consulta solo sus máquinas: las consultas parten de `user_id`, y un servidor ajeno responde 404. Hay un máximo de 10 servidores por usuario.
- Un sistema solo une máquinas y sitios del propio usuario: una máquina o un sitio ajeno se rechaza con 422 y un sistema ajeno responde 404. Los sitios se asignan con una consulta que también parte de `user_id`.
- Procesos vigilados: el dueño elige los nombres en su máquina; vigilante no envía órdenes. El agente solo manda el nombre elegido (nunca línea de órdenes, ruta ni usuario) y el servidor lo rechaza con 422 si no es un nombre simple de hasta 40 caracteres, si hay más de 10 o repetidos, de modo que una clave filtrada no puede llenar la tabla con texto arbitrario.
- El agente rechaza una dirección `http` que no sea de este mismo equipo: fuera de él, la clave solo viaja por HTTPS.

## Frontend y backend

- Un solo origen: el frontend reenvía al backend, así que no se abre CORS.
- Las rutas con sesión van en `routes/web.go`, que aplica CSRF. `routes/api.go` no guarda sesión ni comprueba CSRF: nada que dependa del usuario va ahí.
- La autorización se decide en el backend. Ocultar algo en React no protege nada.
- Las respuestas correctas a `GET` bajo `/api` en `routes/web.go` llevan `Cache-Control: private, no-store`, para que ni el navegador ni un proxy guarden datos del usuario.
- En producción el backend solo responde al host de `APP_URL` y sus subdominios.
- Antes de publicar, declarar nginx como proxy de confianza, para que el backend vea la IP real y sepa si la petición llegó por HTTPS. Mientras no se haga, todos comparten la IP de nginx: el límite de registro es uno para todos los visitantes.
- En desarrollo los puertos solo se publican en `127.0.0.1`. PostgreSQL no tiene contraseña ni puerto publicado.

## Cabeceras de la página

`frontend/nginx.conf` las añade a la página y sus archivos. Lo que viene del backend trae las del framework. El servidor de desarrollo de Vite no las envía: se comprueban con la imagen de producción.

| Cabecera | Valor y motivo |
| --- | --- |
| `Content-Security-Policy` | `default-src 'self'`: solo recursos y conexiones (también el WebSocket) del mismo origen. Sin `object`, y `frame-ancestors 'none'` |
| `X-Content-Type-Options` | `nosniff` |
| `Referrer-Policy` | `same-origin` |
| `X-Frame-Options` | `DENY`, para navegadores sin `frame-ancestors` |

- No se admiten scripts ni estilos en línea. Por eso el que aplica el tema está en `frontend/public/theme.js`. Los estilos que React o el código cambian desde JavaScript sí funcionan.
- Un recurso de otro origen (fuentes, analítica, imágenes) o `data:` exige ampliar la política.
- Falta `Strict-Transport-Security`: corresponde añadirla cuando se publique con HTTPS.

## Secretos

`backend/.env` no se sube al repositorio. `REVERB_APP_SECRET` nunca llega al navegador, y lo que compila Vite es público.
