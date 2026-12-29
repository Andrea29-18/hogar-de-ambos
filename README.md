# Hogar de ambos

App para organizar las actividades de la casa en equipo, entre las personas que viven en ella.

- **Actividades que se repiten solas.** Cada actividad tiene su frecuencia y la app dice qué toca hoy, qué está atrasado y qué ya se hizo. Nadie tiene que acordarse ni recordárselo a nadie.
- **Instrucciones por actividad.** Cómo se limpia cada cosa ("agua caliente + vinagre + aromatizante").
- **Competencia mensual.** Cada actividad vale puntos según su esfuerzo y las atrasadas restan; quien junte más en el mes gana el premio que eligió.
- **Despensa con ubicación.** Cada producto sabe en qué lugar y en qué parte está ("Refri › Puerta"), y si hay, queda poco o se acabó. Con eso se arma sola la lista de compras.

> **Estado:** el backend (API) funciona y tiene pruebas: actividades, penalizaciones, competencia mensual, despensa y login. La interfaz web ya tiene el login, "Hoy", "Competencia" y la edición de actividades; faltan las demás pantallas y los recordatorios. Ver [Plan](#plan).

## Stack

| Capa | Tecnología |
|---|---|
| API | Go: `net/http` de la librería estándar + [pgx](https://github.com/jackc/pgx) |
| Base de datos | PostgreSQL (migraciones SQL embebidas en el binario) |
| Interfaz | React + TypeScript con Vite, Tailwind CSS y [shadcn/ui](https://ui.shadcn.com) *(en desarrollo; será PWA)* |
| Desarrollo | Docker Compose: no necesitas Go, Node ni Postgres instalados |

## Empezar

Requisitos: [Docker](https://docs.docker.com/get-docker/) con Compose.

```sh
git clone <url-del-repo> hogar-de-ambos
cd hogar-de-ambos
docker compose up -d                                    # Postgres + API (:8080) + interfaz (:5173)
docker compose run --rm api go run ./cmd/devseed        # hogar de demostración (Ana y Beto)
curl http://localhost:8080/api/tasks                    # actividades de hoy (modo desarrollo, sin login)
```

Abre la interfaz en <http://localhost:5173>. Las cuentas de demostración son `ana@demo.local` y `beto@demo.local`, con la contraseña `demo-1234`.

La primera vez tarda un poco más porque descarga las imágenes y las dependencias de Go.

Para correr cualquier comando de Go dentro del contenedor:

```sh
./scripts/go.sh test ./...        # Linux / macOS
.\scripts\go.ps1 test ./...       # Windows (PowerShell)
```

### Interfaz y tema

La interfaz está en [`web/`](web/) y recarga sola al guardar un cambio. Para personalizarla, edita [`web/src/theme.css`](web/src/theme.css): ahí están los colores, la tipografía y qué tan redondas son las esquinas. Las decisiones de diseño están en [`web/DESIGN.md`](web/DESIGN.md).

Las dependencias viven en un volumen de Docker. Si quieres que tu editor reconozca los tipos, corre además `npm ci` dentro de `web/`. Por seguridad, [`web/.npmrc`](web/.npmrc) impide que las dependencias ejecuten scripts al instalarse y rechaza versiones con menos de 7 días publicadas.

### Cuentas y login

No hay registro abierto: el hogar y sus cuentas se crean con el comando `admin`, que imprime una contraseña temporal para cada persona. Cada quien la cambia al entrar.

```sh
docker compose run --rm api go run ./cmd/admin hogar -nombre "Nuestra casa" \
  -persona "Ana:ana@correo.com" -persona "Beto:beto@correo.com"
docker compose run --rm api go run ./cmd/admin contrasena -correo ana@correo.com   # restablecer
```

Restablecer una contraseña cierra todas las sesiones de esa cuenta. En producción el comando se corre con `DATABASE_URL` apuntando a la base real.

La sesión se guarda en una cookie `HttpOnly` y `SameSite=Lax` que dura 90 días y se renueva con el uso. Tras 5 intentos fallidos para un mismo correo, el login responde `429` durante 15 minutos.

**Modo desarrollo:** si no hay cookie y `DEV_USER_EMAIL` está definido (en Compose es `ana@demo.local`), la API actúa como ese usuario. Para probar como la otra persona, manda el header `X-Dev-User: beto@demo.local`. En producción `DEV_USER_EMAIL` va vacío. Esto es para usar la API directamente: la interfaz siempre pide login.

## Configuración

Variables de entorno (ver [`.env.example`](.env.example)):

| Variable | Por defecto | Qué es |
|---|---|---|
| `PORT` | `8080` | Puerto HTTP |
| `DATABASE_URL` | Postgres local de Compose | Conexión a PostgreSQL |
| `APP_TIMEZONE` | `America/Mexico_City` | Zona horaria del hogar (define cuándo empieza "hoy") |
| `DEV_USER_EMAIL` | vacío | **Solo desarrollo:** sin cookie de sesión, actúa como este usuario. Vacío en producción |
| `TEST_DATABASE_URL` | vacío | Base para las pruebas de integración; si falta, esas pruebas se saltan |

## Pruebas

```sh
./scripts/go.sh test ./...
```

```sh
docker compose run --rm --no-deps web npm test          # pruebas de la interfaz
docker compose run --rm --no-deps web npm run build     # revisa tipos y compila
```

- `web/src/lib`: textos y reglas de pantalla de las actividades.
- `internal/schedule`: lógica de frecuencias, sin base de datos.
- `internal/auth`: contraseñas (bcrypt), tokens de sesión y contraseñas temporales.
- `internal/store`: utilidades (búsqueda sin acentos).
- `internal/httpapi`: integración por HTTP contra Postgres real, en la base `casa_test`, separada de la de desarrollo.

## Cómo funcionan las frecuencias

| Tipo | Ejemplo | Regla |
|---|---|---|
| `interval` | Lavar ropa cada 3 días | Toca `every_days` después de la última vez; al día siguiente ya está "atrasada" (no hay tolerancia: para eso son los recordatorios) |
| `times_per_day` | Barrer 2 veces al día | Se reinicia cada día |
| `windows` | Basura: 1 vez entre semana y 1 el fin de semana | Una vez dentro de cada grupo de días de la semana (`0` = domingo) |
| `on_demand` | Limpieza extra | Sin calendario; solo suma puntos |

Una actividad que ya está hecha en su periodo no se puede marcar otra vez, para que no se acumulen puntos de más. Cualquiera puede hacer una actividad asignada a otra persona ("robarla"): los puntos son de quien la hace.

**Penalizaciones.** Cuando vence un periodo sin que nadie haga la actividad, se restan sus puntos; el doble si es diaria. Si sigue sin hacerse, se vuelve a restar en cada periodo (cada `every_days`, cada día o cada ventana). Se le cobra a quien la tenía asignada o tomada; si nadie, a todas las personas. La frecuencia es el mínimo: hacerla antes nunca penaliza. Solo se revisan los días que ya terminaron, así que el día en que se crea o se reactiva una actividad no cuenta.

## API

Todas las rutas `/api/*`, salvo el login, requieren sesión (o el usuario de desarrollo). Sin sesión responden `401`.

### Sesión

| Método | Ruta | Qué hace |
|---|---|---|
| POST | `/api/login` | `{email, password}` → datos de la persona y cookie de sesión; `401` si no coinciden, `429` tras muchos intentos |
| POST | `/api/logout` | Cierra la sesión de este dispositivo |
| GET | `/api/me` | Quién soy |
| PUT | `/api/me/password` | `{current, new}`: cambia la contraseña (mínimo 8 caracteres) y cierra las sesiones de los demás dispositivos; `403` si la actual no es correcta |

### Hogar

| Método | Ruta | Qué hace |
|---|---|---|
| GET | `/api/household` | Nombre, `members` (integrantes) y `show_scoreboard`: si se ve el marcador (`null` = todavía no se decide) |
| PUT | `/api/household/scoreboard` | `{enabled}`: mostrar u ocultar el marcador a todo el hogar. Los puntos se cuentan igual |

### Actividades

| Método | Ruta | Qué hace |
|---|---|---|
| GET | `/api/tasks` | Actividades activas con su estado de hoy (atrasadas primero) |
| GET | `/api/tasks?disabled=1` | Actividades deshabilitadas |
| POST | `/api/tasks` | Crear actividad |
| PUT | `/api/tasks/{id}` | Editar actividad (activa o deshabilitada) |
| PUT | `/api/tasks/{id}/enabled` | `{enabled: false}` deshabilita, `true` reactiva. Las actividades nunca se borran |
| POST | `/api/tasks/{id}/complete` | Marcar hecha → `{completion_id, task}`; `409` si ya estaba hecha |
| DELETE | `/api/completions/{id}` | Deshacer un "hecho" propio de las últimas 24 h |
| POST | `/api/tasks/{id}/claim` | Tomarla ("yo me encargo"); no se puede soltar. `409` si está asignada, ya la tomó otra persona o ya está hecha |
| GET | `/api/penalties?month=AAAA-MM` | Penalizaciones del mes (por defecto, el actual) |

Ejemplo de actividad:

```json
{
  "name": "Lavar ropa",
  "instructions": "Separar blanca y de color.",
  "points": 3,
  "schedule": { "kind": "interval", "every_days": 3 },
  "assigned_to": null
}
```

### Competencia

| Método | Ruta | Qué hace |
|---|---|---|
| GET | `/api/scoreboard?month=AAAA-MM` | Marcador del mes (por defecto, el actual): `earned`, `penalties`, `total`, `prize` y `result` (`won`, `lost`, `tied`) de cada quien, de mayor a menor. `closed` dice si el mes ya terminó |
| PUT | `/api/me/prize` | `{description, month?}`: el premio que quiero si gano, para este mes o el siguiente. Vacío lo quita. Responde con el marcador |
| GET | `/api/history?year=AAAA` | Meses cerrados del año y cuántos ganó, perdió y empató cada quien |

### Despensa

Todo cambio responde con la despensa completa: `{places: [...], unplaced: [...], disabled_places: [...]}`.

| Método | Ruta | Qué hace |
|---|---|---|
| GET | `/api/pantry?q=azucar` | Despensa por lugar; con `q` busca ignorando acentos y mayúsculas |
| GET | `/api/shopping` | Lista de compras: lo que queda poco o se acabó, agrupado por lugar |
| POST | `/api/places` | Crear lugar `{name, description}` |
| PUT | `/api/places/{id}` | Editar lugar |
| PUT | `/api/places/{id}/enabled` | Deshabilitar o reactivar. Sus productos se conservan y vuelven al reactivarlo |
| POST | `/api/places/{id}/spots` | Agregar una ubicación al lugar `{name}` |
| PUT / DELETE | `/api/spots/{id}` | Renombrar o borrar ubicación |
| POST | `/api/products` | Crear producto `{name, place_id?, spot_id?, status?}` |
| PUT | `/api/products/{id}` | Cambiar nombre o lugar |
| PUT | `/api/products/{id}/status` | `{status: "ok" \| "low" \| "out"}`: hay, queda poco, se acabó |
| DELETE | `/api/products/{id}` | Borrar producto |

## Documentación

- [Diccionario de datos](docs/diccionario-de-datos.md): términos del proyecto y estructura de cada tabla.

## Arquitectura

Capas simples, al estilo idiomático de Go:

```
httpapi (HTTP)  ──►  store (SQL)  ──►  PostgreSQL
      │                  │
      └────────►  schedule, auth (dominio puro)
```

- `schedule` es el núcleo: decide si una actividad toca, está atrasada o está hecha, y qué periodos vencieron sin hacerse (penalizaciones). No depende de nada del proyecto, por eso se prueba sin base de datos.
- `auth` hace el hash de contraseñas (bcrypt) y de los tokens de sesión. En la base solo se guarda el hash del token, nunca el token.
- `store` es el único paquete que escribe SQL. `httpapi` traduce HTTP ⇄ llamadas al store y errores ⇄ códigos HTTP.
- No hay interfaces "por si acaso": se agregan donde se consumen, cuando hacen falta.

## Estructura

```
cmd/server/          API
cmd/devseed/         hogar de demostración para desarrollo
cmd/admin/           crear hogares y cuentas, restablecer contraseñas
internal/auth/       contraseñas, tokens de sesión (sin HTTP ni SQL)
internal/config/     variables de entorno
internal/db/         conexión y migraciones (migrations/*.sql)
internal/schedule/   lógica pura de frecuencias: ¿toca, atrasada o hecha?
internal/seed/       actividades y lugares iniciales de un hogar nuevo
internal/store/      acceso a datos (el único paquete con SQL)
internal/httpapi/    handlers HTTP
web/                 interfaz (React)
  src/theme.css      colores, tipografía y esquinas
  src/lib/           cliente de la API y reglas de pantalla
  src/components/    componentes (ui/ son los de shadcn/ui)
  src/pages/         pantallas
```

## Plan

1. ✅ Esqueleto, base de datos y lógica de frecuencias
2. ✅ API de actividades
3. ✅ API de despensa y lista de compras
4. ✅ Login (una cuenta por persona)
5. ✅ Tomar actividades, penalizaciones y competencia mensual con premio
6. Interfaz web instalable (PWA) — *en curso*
7. Notificaciones push y despliegue en la nube

Detalle de cambios y pendientes en [CHANGELOG.md](CHANGELOG.md).

## Licencia

[MIT](LICENSE)
