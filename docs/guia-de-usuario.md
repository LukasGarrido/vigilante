# Guía de usuario

Cómo poner vigilante en marcha y cómo se usa. Para los detalles técnicos, ver [Arquitectura](01-arquitectura.md) y [Entorno](05-entorno.md).

- [Parte 1: Desplegar](#parte-1-desplegar)
- [Parte 2: Usar vigilante](#parte-2-usar-vigilante)
- [Problemas frecuentes](#problemas-frecuentes)

---

# Parte 1: Desplegar

## Qué hay que saber antes

Vigilante son varios procesos que trabajan juntos. Con Docker se levantan todos con un solo comando:

| Pieza | Qué hace |
|---|---|
| Panel (`frontend`) | Lo que ves en el navegador |
| API (`backend`) | Guarda los datos y responde al panel |
| Revisor (`scheduler`) | Cada minuto revisa tus sitios |
| Trabajos (`worker`) | Envía los correos sin frenar las revisiones |
| Tiempo real (`reverb`) | Actualiza el panel sin recargar |
| Base de datos (`postgres`) | Guarda sitios, historial y máquinas |
| Correo de prueba (`mailpit`) | Recibe los correos sin enviarlos de verdad |
| Agente (`agent/`) | Opcional. Mide una máquina y manda los datos; **no** va en Docker |

## Estado actual

| Forma de usarlo | Estado |
|---|---|
| En tu propio equipo, con Docker | Funciona. Es la forma probada |
| En un servidor accesible desde internet | **No está listo.** Faltan el compose de producción y la configuración del proxy con HTTPS (ver [más abajo](#hacia-un-servidor-en-internet)) |

Solo revisa mientras el equipo y Docker están encendidos: lo que pasa con todo apagado no se recupera después.

## Desplegar en tu equipo

### Requisitos

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (Windows, macOS o Linux)
- Git

No hace falta instalar Go ni Node: van dentro de las imágenes.

### Pasos

1. Descarga el proyecto y arráncalo:

   ```bash
   git clone https://github.com/LukasGarrido/vigilante.git
   cd vigilante
   docker compose up -d --build
   ```

   El primer arranque tarda unos minutos: instala dependencias, crea `backend/.env`, genera las claves y ejecuta las migraciones.

2. Abre el panel en <http://localhost:5173> y crea una cuenta con **Crear una cuenta**. El registro está abierto en esta configuración de desarrollo.

3. Los correos de aviso no salen a internet: llegan a la bandeja de pruebas en <http://localhost:8025>.

### Comprobar que todo funciona

```bash
docker compose ps
```

Todos los servicios deben estar `Up`; `backend` y `postgres` con `(healthy)`. Si algo falla, `docker compose logs -f` muestra qué.

### Probar una caída con el sitio de prueba

```bash
docker compose exec backend laravel db:seed
docker compose stop target
docker compose exec backend laravel sites:check
```

El sitio `Target` pasa a *Caído*. Con `docker compose start target` vuelve a *En línea*. El correo de caída sale si el sitio sigue sin responder 2 minutos.

### Parar, reanudar y actualizar

| Quieres | Comando |
|---|---|
| Parar (los datos se conservan) | `docker compose down` |
| Volver a arrancar | `docker compose up -d` |
| Parar y **borrar todos los datos** | `docker compose down -v` |
| Actualizar a la última versión | `git pull` y `docker compose up -d --build` |
| Ver lo que hace cada servicio | `docker compose logs -f <servicio>` |

Si una actualización cambia la base de datos y empiezan a salir errores como `cached plan must not change result type`, reinicia `backend`, `worker` y `scheduler`:

```bash
docker compose restart backend worker scheduler
```

### Configuración

Lo que define `compose.yaml` manda sobre `backend/.env`. Las más útiles:

| Variable | Para qué | Por defecto |
|---|---|---|
| `ALLOW_REGISTRATION` | Si cualquiera puede crear una cuenta | `true` en compose, `false` en `.env.example` |
| `MAX_SITES_PER_USER` | Sitios por usuario | 20 |
| `MONITOR_TIMEOUT` | Segundos que se espera la respuesta de un sitio | 10 |
| `MAIL_HOST`, `MAIL_PORT`, `MAIL_USERNAME`, `MAIL_PASSWORD` | Servidor de correo (SMTP) | Mailpit |

La lista completa está en [Entorno](05-entorno.md) y en `backend/.env.example`.

### Recibir los correos de verdad

Por defecto los correos se quedan en Mailpit. Para recibirlos en tu bandeja, apunta las variables `MAIL_*` de `compose.yaml` a un servidor SMTP real (el de tu proveedor de correo) y reinicia `backend`, `worker` y `scheduler`.

## Hacia un servidor en internet

Esto **todavía no se ha probado**: es lo que hay y lo que falta.

**Lo que existe**

- Imágenes de producción: el `Dockerfile` del backend tiene un destino `prod` (binario único) y el del frontend un destino `prod` (nginx con la página compilada y las cabeceras de seguridad).
- `frontend/nginx.conf` ya reenvía `/api`, `/broadcasting` y el WebSocket (`/app/`) a los servicios internos.

**Lo que falta o hay que decidir**

- Un `compose` de producción (sin montajes de código ni `air`), con los mismos servicios que el de desarrollo: API, worker (`queue:work`), scheduler (`schedule:work`) y Reverb (`reverb:start`).
- HTTPS por delante, con un proxy como nginx, Caddy o Traefik, y declararlo como proxy de confianza en el backend. Sin eso, todos los visitantes comparten la IP del proxy y el límite de registro es uno para todos.
- Una contraseña de PostgreSQL: en desarrollo no tiene y no publica ningún puerto.
- Variables de producción: `APP_ENV=production`, `APP_DEBUG=false`, `APP_URL` con tu dominio `https`, `DATABASE_URL` con contraseña, `MAIL_*` reales y las claves `APP_KEY` y `REVERB_APP_*` generadas.
- `MONITOR_ALLOWED_HOSTS` **vacía**: en producción no se admiten excepciones a la protección contra direcciones internas.
- Decidir quién puede registrarse: `ALLOW_REGISTRATION=false` y cuentas creadas a mano, o registro abierto con sus límites.
- Copias de seguridad de la base de datos y un sitio donde guardarlas.

Los motivos de cada punto están en [Seguridad](04-seguridad.md).

## Desplegar el agente

El agente mide la máquina donde corre. Por eso va **fuera de Docker**: dentro de un contenedor mediría el contenedor.

1. Compila el agente (con Docker, sin instalar Go):

   ```powershell
   docker run --rm -v "${PWD}/agent:/src" -w /src golang:1.27-trixie sh -c 'GOOS=windows CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/vigilante-agent.exe . && GOOS=linux CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/vigilante-agent-linux .'
   ```

   Quedan `agent/dist/vigilante-agent.exe` (Windows) y `agent/dist/vigilante-agent-linux` (Linux).

2. En el panel, crea la clave de la máquina (ver [Tu equipo](#tu-equipo) y [Tus servidores](#tus-servidores)). Se muestra **una sola vez**.

3. Copia el binario a la máquina y ejecútalo con la clave:

   ```powershell
   $env:VIGILANTE_KEY = '<la clave>'
   .\vigilante-agent.exe -url http://localhost:5173
   ```

   ```bash
   VIGILANTE_KEY='<la clave>' ./vigilante-agent-linux -url https://vigilante.tu-dominio.com
   ```

| Opción | Para qué |
|---|---|
| `-url` (o `VIGILANTE_URL`) | Dirección de vigilante |
| `-every` | Cada cuánto envía (30 s por defecto) |
| `-watch nginx,postgres` (o `VIGILANTE_WATCH`) | Procesos a vigilar, por nombre |
| `-once` | Mide y muestra los datos sin enviarlos: sirve para probar |

Reglas importantes:

- Fuera de tu propio equipo, la dirección debe ser `https`: el agente se niega a enviar la clave por `http` a otra máquina.
- La máquina vigilada tiene que poder llegar a vigilante. Vigilante nunca se conecta a ella ni le manda órdenes.
- El agente se queda corriendo en esa terminal. Para que arranque solo con la máquina hay que registrarlo como servicio o tarea programada; **eso no está automatizado todavía**.

---

# Parte 2: Usar vigilante

## Entrar

- **Crear una cuenta:** en la pantalla de entrada, *Crear una cuenta* (solo si el registro está abierto).
- **Iniciar sesión:** correo y contraseña. Tras 5 intentos fallidos en un minuto hay que esperar.
- Al entrar se abre tu **perfil**.
- **Cerrar sesión** está abajo en la barra lateral. Si tienes varias pestañas, se cierran todas.

La barra lateral (a la derecha en pantallas anchas) tiene las secciones, el botón de tema claro y oscuro y tu nombre. Se puede ocultar con `›`. En pantallas estrechas pasa arriba, tras el botón *Menú*.

## Tu perfil

Es la primera pantalla tras entrar. Muestra tu nombre, tu correo y desde cuándo existe la cuenta, y un resumen:

- **Sitios:** cuántos están en línea.
- **Servidores y equipo:** cuántas máquinas están enviando datos.
- **Sistemas:** cuántos están en orden.

Debajo, **Requiere atención** lista lo que está caído, sin conexión o con problemas, y cada elemento te lleva a su módulo. Si todo está bien dice *Todo en orden*.

No tiene entrada en el menú: para volver, pulsa tu nombre abajo en la barra lateral.

## Sitios

Es la sección principal: vigila páginas web y avisa cuando una se cae.

### Añadir un sitio

*Añadir sitio* → nombre y dirección (`http://` o `https://`). Se revisa cada minuto.

- Hay un máximo por usuario (20 por defecto).
- Las direcciones internas (`localhost`, redes privadas, etc.) están bloqueadas: se aceptan al registrarlas, pero el sitio aparecerá caído. Es una protección para que nadie use vigilante para sondear la red donde corre.

### Entender el panel

Arriba hay cuatro cajas: **En línea**, **Caídos**, **Respuesta** (media de 24 horas y el sitio más lento) y **Disponibilidad** (24 h y 7 d).

Cada sitio muestra:

| Dato | Qué significa |
|---|---|
| Estado | *En línea*, *Caído* o *Sin revisar* (aún sin primera revisión) |
| Franja | Las últimas 24 horas en tramos de media hora; un tramo rojo tuvo fallos |
| Código y tiempo | El último código HTTP y cuánto tardó |
| Disponibilidad | Porcentaje de revisiones correctas en 24 horas y 7 días |

Un sitio está **en línea** si responde con un código 2xx o 3xx. Cualquier otro (404, 500…) o no responder, lo marca caído.

**Reintento:** si la primera revisión falla por algo que suele ser momentáneo (tiempo agotado, conexión perdida, fallo de DNS o error 5xx), se repite una vez a los 2 segundos. El sitio solo se marca caído si falla las dos veces.

### Ver el detalle

Pulsa un sitio para abrirlo. Verás:

- La **fiabilidad**: caídas y tiempo caído en 7 días, p95 (el tiempo que no superó el 95 % de las respuestas) y desde cuándo no hay caídas.
- La gráfica del **tiempo de respuesta** de 24 horas.
- Las **últimas caídas**, con motivo y duración. Una caída en curso sigue sumando tiempo.
- **Comparar con una máquina:** superpone el tiempo de respuesta con la CPU de una de tus máquinas, para ver si suben juntos.

### Ordenar

Arriba de la lista: *Caídos primero*, *Más lentos* o *Menor disponibilidad*.

### Editar y borrar

- **Editar:** nombre o dirección. Pide confirmación. Si cambias la dirección se borran las revisiones de la anterior (no tendrían sentido para el sitio nuevo); si solo cambias el nombre no.
- **Borrar:** pide confirmación y elimina también su historial.

### Cuándo llega el correo

| Situación | Qué ocurre |
|---|---|
| Se cae | El panel se pone rojo cuando la caída se confirma. El correo *«X está caído»* sale solo si **sigue caído 2 minutos después** |
| Se recupera | Llega *«X se recuperó»* (solo si ya habías recibido el de caída) |
| Cae menos de 2 minutos | El panel lo registra, pero **no se envía ningún correo** |

## Tu equipo

Mide la salud del ordenador donde corre el agente: CPU, memoria, disco y tiempo encendido.

1. **Tu equipo** → *Conecta tu equipo* → ponle un nombre (por ejemplo, *Mi PC*) y pulsa *Crear clave*.
2. Aparece la **clave del agente**, que empieza por `vgl_`. **Se muestra una sola vez**: cópiala (*Copiar*) y pulsa *Ya la guardé*. Si la pierdes, crea una nueva; la anterior deja de funcionar al instante.
3. Ejecuta el agente en esa máquina con la clave (ver [Desplegar el agente](#desplegar-el-agente)).

En unos segundos el panel muestra el estado *En línea* y las gráficas. Tienes **un equipo** por cuenta.

Si el agente deja de enviar datos durante más de 2 minutos, la máquina pasa a *Sin conexión* y llega un correo *«X dejó de enviar datos»*; cuando vuelve, *«X volvió a enviar datos»*. Si el disco llega al 90 %, *«El disco de X está casi lleno»*. Cada aviso se envía una vez, no se repite.

## Tus servidores

Igual que Tu equipo, pero para hasta **10 servidores**, cada uno con su clave.

### Conectar un servidor

*Tus servidores* → *Añadir servidor* → nombre (por ejemplo, *Web 1*) → *Crear clave* → copia la clave → instala el agente en el servidor.

### Vista general

Arriba, tres cifras: servidores en línea, CPU media y el disco más lleno. Debajo, una tarjeta por servidor con su estado, CPU, memoria y disco, y los que tienen problemas (sin conexión o disco casi lleno) destacados.

### Dashboard de un servidor

Pulsa un servidor para abrir su dashboard:

- **Selector de rango:** 1 h, 6 h, 24 h o 7 d. El rango cambia el tamaño de cada punto de las gráficas (de 1 minuto a 1 hora) para que siempre se lean bien.
- **Cifras de ahora:** CPU, memoria, disco y tiempo encendido.
- **Resumen del rango:** CPU media y pico, pico de memoria y tiempo sin datos.
- **Franja de datos:** los tramos en los que el agente sí envió datos.
- **Gráficas** de CPU, memoria y disco, con una línea roja en el 90 %.
- **Todos los servidores** vuelve a la lista.

Los datos se conservan **7 días**.

### Cambiar la clave o desconectar

Desde el dashboard puedes pulsar *Crear clave nueva* (la anterior deja de valer) o *Desconectar* el servidor. Desconectar borra la máquina y todos sus datos, y pide confirmación.

## Sistemas

Un sistema junta **una máquina y los sitios que corren sobre ella**, para ver todo junto: si la tienda está caída, cuánto tarda y qué le pasa al servidor en ese momento.

### Crear un sistema

*Sistemas* → *Añadir sistema*:

- **Nombre** (por ejemplo, *Tienda online*).
- **Máquina:** una de las tuyas, o *Ninguna máquina*.
- **Sitios:** marca los que ya vigilas. Un sitio solo puede estar en un sistema: si ya estaba en otro, pasa a este (el formulario lo avisa).

Puedes tener hasta 20 sistemas.

### Leer la tarjeta

Cada sistema muestra un estado (*Todo en orden*, *1 sitio caído*, *1 proceso detenido*…), la máquina con su CPU, memoria y disco, y el número de sitios. Pulsa la tarjeta para abrirla:

- Los **sitios** con su estado, tiempo de respuesta y última revisión.
- Los **procesos vigilados** (ver abajo).
- La gráfica **Latencia, CPU y memoria**: las tres líneas sobre el mismo eje de 24 horas. La latencia es la media de los sitios; la CPU y la memoria, las de la máquina (la memoria va a rayas). Si suben juntas, algo las une. Pasa el ratón por la gráfica para ver los valores de cada hora.

### Vigilar procesos

Para saber si `nginx` o `postgres` siguen corriendo, arranca el agente de esa máquina con los nombres:

```bash
./vigilante-agent-linux -url https://vigilante.tu-dominio.com -watch nginx,postgres
```

Por cada proceso verás si está **en marcha** o **detenido**, cuántos hay y lo que consumen. Un proceso detenido pone el sistema en rojo (solo si la máquina está enviando datos; si no, se muestra *Sin datos*).

Reglas de privacidad: solo se envía el **nombre** que escribiste, nunca la línea de órdenes, la ruta ni el usuario del proceso, porque pueden contener contraseñas. Los procesos los eliges tú en la máquina, al arrancar el agente: vigilante no puede pedirle que vigile otra cosa. Máximo 10, con solo letras, números, punto, guion y guion bajo.

De cada proceso se guarda solo la **última lectura**, no su historial.

### Editar y borrar

- **Editar:** cambia nombre, máquina o sitios. Pide confirmación antes de guardar.
- **Borrar:** pide confirmación. Solo deshace la agrupación: los sitios y la máquina **no se tocan**.

Si borras una máquina, el sistema se queda sin máquina pero sigue existiendo.

## Límites y datos

| Qué | Límite |
|---|---|
| Sitios por usuario | 20 (configurable) |
| Servidores por usuario | 10 |
| Equipo por usuario | 1 |
| Sistemas por usuario | 20 |
| Procesos vigilados por máquina | 10 |
| Historial de sitios y de máquinas | 7 días |
| Revisiones | Cada minuto, 10 sitios a la vez |
| Envío del agente | Cada 30 segundos |

Cada usuario ve **solo lo suyo**: lo de otra cuenta no aparece ni se puede abrir.

---

# Problemas frecuentes

**Un sitio sale caído pero funciona en mi navegador.**
Vigilante lo revisa desde donde corre (tu equipo, dentro de Docker), no desde tu navegador. Mira el motivo en el detalle: *timeout* suele ser una respuesta lenta o un equipo muy cargado; *dns error* o *connection failed*, un problema de red desde Docker; *blocked address*, que la dirección es interna y está bloqueada a propósito. El reintento automático ya absorbe los fallos aislados; si se repite, sube `MONITOR_TIMEOUT`.

**No me llega ningún correo.**
En esta configuración los correos van a Mailpit (<http://localhost:8025>), no a internet. Además, una caída de menos de 2 minutos no envía nada.

**El panel no se actualiza solo.**
Mira que el servicio `reverb` esté `Up` (`docker compose ps`). Sin él, la información llega al recargar o a los pocos segundos de la siguiente revisión.

**Perdí la clave del agente.**
No se puede recuperar: se guarda solo un resumen. Crea una **clave nueva** desde el panel (la anterior deja de funcionar) y arranca el agente con ella.

**El agente dice «la dirección debe ser https».**
Es a propósito: fuera de tu propio equipo, la clave solo viaja por HTTPS. Usa una dirección `https` o, si es el mismo equipo, `http://localhost:5173`.

**La máquina sale «Sin conexión» aunque el agente corre.**
Pasa tras 2 minutos sin recibir datos. Revisa en la terminal del agente si imprime *no se pudo enviar* (clave equivocada o vigilante inalcanzable) y si la hora del equipo es correcta. La hora que cuenta es la del servidor de vigilante, no la de la máquina.

**Los sitios dejaron de revisarse.**
Con Docker o el equipo apagados no se revisa nada, y lo perdido no se recupera. Comprueba que `scheduler` esté `Up`. Si se acaba de actualizar una versión, reinicia `backend`, `worker` y `scheduler`.

**Quiero empezar de cero.**
`docker compose down -v` borra la base de datos y todo lo guardado. Después, `docker compose up -d`.
