# Plan

Cada paso termina con algo que se puede probar.

## Paso 0: crear el proyecto

- [ ] Instalar el CLI de Laravel ([entorno](05-entorno.md))
- [ ] Crear el proyecto en este repositorio sin perder `LICENSE`, `README.md`, `AGENTS.md` ni `docs/`
- [ ] Levantar PostgreSQL y ejecutar las migraciones

**Listo cuando:** `laravel dev` muestra la página inicial.

## Paso 1: tabla `sites` y comando de revisión

- [ ] Migraciones y modelos de `sites` y `checks`
- [ ] `monitor/probe.go`, `monitor/guard.go` y `monitor/record.go`
- [ ] Comando `sites:check` (secuencial)
- [ ] Contenedor `target`

**Listo cuando:** el comando guarda estado y tiempo de respuesta, y detecta que `target` se apagó. Las IPs internas no autorizadas se rechazan.

## Paso 2: programarlo cada minuto

- [ ] `EveryMinute()` con `WithoutOverlapping()` en `commands/schedule.go`
- [ ] Servicio `scheduler` en el compose
- [ ] Limpieza diaria de `checks`

**Listo cuando:** aparecen revisiones nuevas cada minuto sin ejecutar nada a mano.

## Paso 3: revisiones concurrentes

- [ ] `task.Each` con límite de 10
- [ ] Timeout por sitio

**Listo cuando:** una prueba demuestra que nunca hay más de 10 a la vez y que un sitio caído no cancela los demás.

## Paso 4: alertas por cola

- [ ] Tabla `incidents`
- [ ] Eventos `SiteWentDown` y `SiteRecovered`
- [ ] Job `SendAlert` y los dos correos
- [ ] Servicios `worker` y `mailpit`

**Listo cuando:** apagar `target` genera un solo correo, y encenderlo, otro.

## Paso 5: panel en vivo

- [ ] Autenticación y policies
- [ ] CRUD de sitios y panel en React
- [ ] Broadcasting de los cambios, servicio `reverb`

**Listo cuando:** el panel cambia a rojo y a verde sin recargar, y un usuario no recibe eventos de otro.

## Paso 6: workflow de incidentes

- [ ] Tablas de workflow y `workflows/incident.go`
- [ ] Los listeners inician y reanudan el workflow
- [ ] Pruebas de los [casos de alertas](03-alertas.md#casos-a-cubrir-con-pruebas)

**Listo cuando:** una caída de menos de 2 minutos no envía correo y una más larga envía los dos.
