# Referencias

Laravel Go está en beta desde el 2 de diciembre de 2026. Antes de la versión 1.0 la API puede cambiar. Consulta la documentación oficial antes de escribir código.

## Documentación instalada

El módulo trae la documentación de la versión en uso (`go.laravel.com` v0.2.0). Tiene prioridad sobre la web:

```
docker compose exec backend sh -c 'ls $(go list -m -f "{{.Dir}}" go.laravel.com)/docs'
```

## Documentación oficial

- [Anuncio](https://laravel.com/blog/introducing-laravel-for-go)
- [Instalación](https://laravel.com/go/docs/installation)
- [Estructura](https://laravel.com/go/docs/structure)
- [Rutas](https://laravel.com/go/docs/routing)
- [Tareas concurrentes](https://laravel.com/go/docs/tasks)
- [Scheduler](https://laravel.com/go/docs/scheduling)
- [Colas](https://laravel.com/go/docs/queues)
- [Workflows](https://laravel.com/go/docs/workflows)
- [Broadcasting](https://laravel.com/go/docs/broadcasting)
- [Autenticación](https://laravel.com/go/docs/authentication)
- [CSRF](https://laravel.com/go/docs/csrf)
- [Despliegue](https://laravel.com/go/docs/deployment)

## Por confirmar

- [ ] Cómo se define un comando propio (paso 1)
- [ ] Si `task.Each` cancela el resto cuando una función falla, y qué contexto recibe fuera de una petición HTTP (paso 3)
- [ ] Si el mail admite SMTP, necesario para Mailpit. Si no, usar el mailer `log` (paso 4)
- [ ] Rutas de login y registro: el framework da la autenticación por sesión, pero no las rutas (paso 5)
- [ ] Si `workflow.Resume` se conserva cuando llega antes de `WaitFor` (paso 6)

Al resolver un punto, márcalo y anota la respuesta aquí.
