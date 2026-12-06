# AGENTS.md

Instrucciones para agentes de código que trabajen en este repositorio.

## Proyecto

Vigilante de sitios web con alertas en vivo, con una API en Laravel Go (beta) en `backend/`, un frontend React + Vite + Tailwind en `frontend/` y PostgreSQL. Es un proyecto para aprender el framework.

Estado actual: pasos 1 a 7 implementados. El scheduler ejecuta `sites:check` cada minuto y revisa 10 sitios a la vez.

Todo se ejecuta en Docker: usa `docker compose exec backend` para `go` y `laravel`, y `docker compose exec frontend` para `npm`.

## Antes de escribir código

1. Lee [docs/01-arquitectura.md](docs/01-arquitectura.md) y el issue del paso actual ([issues](https://github.com/LukasGarrido/vigilante/issues), o `gh issue view <número>`).
2. **No des por conocida la API de Laravel Go.** Es una beta de diciembre de 2026 y no se parece necesariamente a Laravel PHP. Confírmala en la [documentación oficial](docs/06-referencias.md) o en el código del módulo instalado.
3. Trabaja un paso del plan cada vez. No adelantes los siguientes.

## Reglas del proyecto

- La documentación va en español. El código (nombres, archivos, tablas) va en inglés.
- `backend/` y `frontend/` no comparten código ni dependencias: solo se hablan por HTTP y WebSockets.
- Dentro de `backend/`, sigue las convenciones de carpetas del framework. Antes de tocarlo, lee [backend/AGENTS.md](backend/AGENTS.md).
- El backend responde JSON. No uses Inertia ni vistas para la interfaz.
- En `frontend/src/`: `pages/` para pantallas, `features/<dominio>/` para lo propio de un dominio y `components/` para piezas compartidas.
- Un prefijo nuevo hacia el backend o Reverb se añade en `frontend/vite.config.ts` y en `frontend/nginx.conf`.
- `backend/monitor/probe.go` no toca la base de datos. `monitor` no envía correos ni conoce los workflows: emite eventos.
- Un sitio caído es un resultado, no un `error` de Go.
- Toda petición a una URL de usuario pasa por el cliente protegido de `monitor`. Nunca uses un cliente HTTP sin ese bloqueo. Ver [docs/04-seguridad.md](docs/04-seguridad.md).
- Toda consulta de sitios respeta al usuario dueño.
- No subas `.env` ni secretos.

## Comandos

Ver [docs/05-entorno.md](docs/05-entorno.md). Antes de dar algo por terminado:

```
docker compose exec backend sh -c 'gofmt -l . && go vet ./... && go test ./...'
docker compose exec frontend npm run build
```

## Al terminar un cambio

- Comprueba el criterio "Listo cuando" del issue y marca sus tareas. Cierra el issue solo cuando se cumpla.
- Si cambiaste una decisión de diseño, actualiza el documento correspondiente.
- Si resolviste un punto de "Por confirmar", anótalo en [docs/06-referencias.md](docs/06-referencias.md) y márcalo en el issue.
- Haz commit solo cuando se pida.
