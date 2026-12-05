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
- Si se publica: registro de usuarios cerrado al principio y un máximo de sitios por usuario.

## Frontend y backend

- Un solo origen: el frontend reenvía al backend, así que no se abre CORS.
- Las rutas con sesión van en `routes/web.go`, que aplica CSRF. `routes/api.go` no guarda sesión ni comprueba CSRF: nada que dependa del usuario va ahí.
- La autorización se decide en el backend. Ocultar algo en React no protege nada.
- En producción el backend solo responde al host de `APP_URL` y sus subdominios.
- Antes de publicar, declarar nginx como proxy de confianza, para que el backend vea la IP real y sepa si la petición llegó por HTTPS.
- En desarrollo los puertos solo se publican en `127.0.0.1`. PostgreSQL no tiene contraseña ni puerto publicado.

## Secretos

`backend/.env` no se sube al repositorio. `REVERB_APP_SECRET` nunca llega al navegador, y lo que compila Vite es público.
