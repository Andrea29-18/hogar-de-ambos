# Diccionario de datos

Términos del proyecto y estructura de la base de datos (PostgreSQL).

**Regla:** la documentación y la interfaz usan los términos en español de la
columna "Término". El código y la base usan los nombres en inglés de la
columna "En el código". Si se agrega o cambia una tabla, se actualiza este
documento en el mismo commit que la migración.

## Glosario

### Hogar y personas

| Término | En el código | Definición |
|---|---|---|
| Hogar | `household` · tabla `households` | Grupo de personas que comparten actividades y despensa. Todo dato pertenece a un hogar. |
| Integrante | `user` · tabla `users` | Persona con cuenta dentro de un hogar. |
| Sesión | `session` · tabla `sessions` | Inicio de sesión activo de un integrante en un dispositivo. |

### Actividades

| Término | En el código | Definición |
|---|---|---|
| Actividad | `task` · tabla `tasks` | Algo que hay que hacer en el hogar de forma recurrente (barrer, lavar ropa…). |
| Instrucciones | `instructions` | Cómo se hace esa actividad en este hogar. |
| Puntos | `points` | Valor de la actividad (1–10) según su esfuerzo. Cuentan para la competencia. |
| Frecuencia | `schedule` | Regla que dice cada cuándo toca una actividad. Es el **mínimo**: hacerla antes no penaliza. |
| Asignada | `assigned_to` | Integrante responsable fijo de la actividad (por ejemplo, el cuarto de cada quien). |
| Realización | `completion` · tabla `completions` | Registro de que un integrante hizo una actividad. Guarda los puntos que valía en ese momento. |
| Robar | — | Hacer una actividad asignada a otro integrante. Es válido: los puntos son de quien la hace. |
| Deshabilitada | `disabled` | Actividad que ya no aplica. No se borra: conserva su historial y se puede reactivar. |
| Tomar | `claim`, `claimed_by` | Que un integrante se haga responsable de una actividad sin asignar. No se puede soltar: dura hasta que alguien la hace. Si ese "hecho" se deshace, vuelve a contar. |
| Penalización | `penalty` · tabla `penalties` | Puntos que se restan cuando vence un periodo de la actividad sin hacerse: sus puntos, el doble si es diaria, y otra vez por cada periodo más. Se le cobra a la persona asignada, a la que la tomó o, si nadie, a todas. |
| Diaria | `IsDaily` | Actividad de cada día (`interval` cada 1 día, o `times_per_day`). Penaliza el doble. |

**Tipos de frecuencia** (`schedule_kind`):

| Término | Valor | Ejemplo |
|---|---|---|
| Cada N días | `interval` | Lavar ropa cada 3 días |
| Veces al día | `times_per_day` | Barrer 2 veces al día |
| Ventanas semanales | `windows` | Basura: 1 vez entre semana y 1 el fin de semana |
| A demanda | `on_demand` | Limpieza extra cuando algo se ve sucio |

**Estado de una actividad hoy** (calculado, no se guarda):

| Término | Valor | Significado |
|---|---|---|
| Atrasada | `overdue` | Ya pasó el día en que le tocaba (no hay tolerancia) |
| Toca hoy | `due` | Ya le toca |
| Hecha | `done` | Ya se hizo en el periodo actual |
| Próxima | `upcoming` | Todavía no toca (`due_in` dice en cuántos días) |
| A demanda | `on_demand` | Sin calendario |

### Competencia

| Término | En el código | Definición |
|---|---|---|
| Marcador | `Scoreboard` | Puntos de cada integrante en un mes: ganados por actividades hechas menos penalizaciones. Se calcula, no se guarda. |
| Mostrar marcador | `show_scoreboard` | Decisión del hogar: si se ve o no el marcador. Vale para todos los integrantes; los puntos se cuentan igual. |
| Premio | `prize` · tabla `prizes` | Lo que elige cada integrante para sí si gana el mes. |
| Resultado | `result`: `won`, `lost`, `tied` | Gana quien tiene más puntos; si varias personas empatan arriba, empatan; las demás pierden. En el mes en curso dice cómo va. |
| Mes cerrado | `closed` | Mes que ya terminó: su resultado ya no cambia. |
| Historial ("wrapped") | `History` | Meses cerrados de un año y cuántos ganó, perdió y empató cada integrante. |

### Despensa

| Término | En el código | Definición |
|---|---|---|
| Despensa | `pantry` | Todo lo que se guarda en el hogar, organizado por lugar. |
| Lugar | `place` · tabla `places` | Mueble o espacio donde se guardan productos (Alacena, Refri…). Se deshabilita, no se borra. |
| Ubicación | `spot` · tabla `spots` | Parte de un lugar (Refri › Puerta). Opcional. |
| Producto | `product` · tabla `products` | Algo que se guarda y se compra. |
| Lista de compras | `shopping` | Productos que quedan poco o se acabaron, agrupados por lugar. Se calcula, no se guarda. |

**Estado de un producto** (`status`):

| Término | Valor |
|---|---|
| Hay | `ok` |
| Queda poco | `low` |
| Se acabó | `out` |

## Diagrama

```mermaid
erDiagram
    households ||--o{ users : "tiene"
    households ||--o{ tasks : "tiene"
    households ||--o{ places : "tiene"
    households ||--o{ products : "tiene"
    users ||--o{ prizes : "elige"
    users ||--o{ sessions : "inicia"
    users ||--o{ completions : "realiza"
    users |o--o{ tasks : "asignada a"
    users |o--o{ tasks : "tomada por"
    tasks ||--o{ completions : "se registra en"
    tasks ||--o{ penalties : "genera"
    users ||--o{ penalties : "recibe"
    places ||--o{ spots : "se divide en"
    places |o--o{ products : "guarda"
    spots |o--o{ products : "guarda"
    users |o--o{ products : "actualizó"
```

## Tablas

Convenciones:
- Los `id` son `BIGSERIAL`, es decir, enteros autoincrementales.
- Las fechas son `TIMESTAMPTZ`: se guardan en UTC y la API las convierte a la zona del hogar (`APP_TIMEZONE`).

### `households`: hogares

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `id` | BIGSERIAL | no | autoincremental | Identificador (PK) |
| `name` | TEXT | no | | Nombre del hogar |
| `show_scoreboard` | BOOLEAN | sí | | Si se ve el marcador, para todo el hogar. `NULL` = todavía no se decide y la app lo pregunta |
| `created_at` | TIMESTAMPTZ | no | `now()` | Fecha de creación |

### `users`: integrantes

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `id` | BIGSERIAL | no | autoincremental | Identificador (PK) |
| `household_id` | BIGINT | no | | Hogar al que pertenece → `households.id` (si se borra el hogar, se borra) |
| `name` | TEXT | no | | Nombre visible |
| `email` | TEXT | no | | Correo para iniciar sesión. **Único**, en minúsculas |
| `password_hash` | TEXT | no | | Hash bcrypt de la contraseña; nunca la contraseña en claro. `!` = cuenta sin contraseña (no puede entrar) |
| `created_at` | TIMESTAMPTZ | no | `now()` | Fecha de alta |

### `sessions`: sesiones

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `token_hash` | BYTEA | no | | Hash del token de sesión (PK). El token en claro solo lo tiene el navegador |
| `user_id` | BIGINT | no | | Integrante → `users.id` (si se borra, se borra) |
| `expires_at` | TIMESTAMPTZ | no | | Vencimiento: 90 días después del login. Se renueva al usarla cuando le queda menos de la mitad |

### `tasks`: actividades

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `id` | BIGSERIAL | no | autoincremental | Identificador (PK) |
| `household_id` | BIGINT | no | | Hogar → `households.id` |
| `name` | TEXT | no | | Nombre (1–80 caracteres) |
| `instructions` | TEXT | no | `''` | Cómo se hace (hasta 2000 caracteres) |
| `points` | INT | no | `1` | Puntos, de 1 a 10 |
| `schedule_kind` | TEXT | no | | Tipo de frecuencia: `interval`, `times_per_day`, `windows`, `on_demand` |
| `every_days` | INT | sí | | Solo `interval`: cada cuántos días (1–365) |
| `times_per_day` | INT | sí | | Solo `times_per_day`: veces por día (1–10) |
| `windows` | JSONB | sí | | Solo `windows`: grupos de días de la semana, `0` = domingo. Ej. `[[1,2,3,4,5],[6,0]]` |
| `assigned_to` | BIGINT | sí | | Integrante asignado → `users.id` (si se borra, queda sin asignar) |
| `claimed_by` | BIGINT | sí | | Integrante que la tomó → `users.id` (si se borra, queda sin tomar). Se borra al asignarla |
| `claimed_at` | TIMESTAMPTZ | sí | | Cuándo la tomó. La toma ya no cuenta si hay una realización posterior |
| `disabled` | BOOLEAN | no | `false` | Deshabilitada: no aparece ni se puede realizar |
| `penalized_until` | DATE | no | `CURRENT_DATE` | Último día ya revisado en busca de atrasos. Empieza en el día de creación (o de reactivación), que nunca penaliza. Deshacer un "hecho" lo regresa a la víspera de ese día |
| `created_at` | TIMESTAMPTZ | no | `now()` | Fecha de creación |

Las columnas de frecuencia que no corresponden al tipo quedan en `NULL`.

### `completions`: realizaciones

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `id` | BIGSERIAL | no | autoincremental | Identificador (PK) |
| `task_id` | BIGINT | no | | Actividad → `tasks.id` |
| `user_id` | BIGINT | no | | Quién la hizo → `users.id` (se lleva los puntos) |
| `points` | INT | no | | Puntos que valía la actividad en ese momento: cambiar el valor después no altera meses pasados |
| `done_at` | TIMESTAMPTZ | no | `now()` | Cuándo se hizo |

Índices: `(task_id, done_at DESC)` para "¿cuándo se hizo por última vez?" y `(user_id, done_at)` para el marcador del mes.

### `penalties`: penalizaciones

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `id` | BIGSERIAL | no | autoincremental | Identificador (PK) |
| `task_id` | BIGINT | no | | Actividad atrasada → `tasks.id` |
| `user_id` | BIGINT | no | | A quién se le resta → `users.id` |
| `day` | DATE | no | | Día en que venció el periodo sin hacerse; decide a qué mes cuenta |
| `points` | INT | no | | Puntos que se restan (positivo), fijados en ese momento |
| `created_at` | TIMESTAMPTZ | no | `now()` | Cuándo se registró |

Único: `(task_id, user_id, day)`, para no cobrar dos veces lo mismo. Índice `(user_id, day)` para el marcador del mes. Se generan al consultar actividades o penalizaciones, revisando los días que ya terminaron (hasta ayer).

### `prizes`: premios

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `user_id` | BIGINT | no | | Quién lo eligió → `users.id` (si se borra, se borra) |
| `month` | DATE | no | | Primer día del mes al que aplica |
| `description` | TEXT | no | | Qué quiere si gana (hasta 200 caracteres) |

PK: `(user_id, month)`. Solo se puede elegir para el mes en curso o el siguiente.

### `places`: lugares

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `id` | BIGSERIAL | no | autoincremental | Identificador (PK) |
| `household_id` | BIGINT | no | | Hogar → `households.id` |
| `name` | TEXT | no | | Nombre (1–40). **Único por hogar**, sin distinguir mayúsculas |
| `description` | TEXT | no | `''` | Dónde está o qué guarda (hasta 200) |
| `sort` | INT | no | `0` | Orden en pantalla |
| `disabled` | BOOLEAN | no | `false` | Deshabilitado: sus productos se muestran aparte hasta reactivarlo |

### `spots`: ubicaciones

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `id` | BIGSERIAL | no | autoincremental | Identificador (PK) |
| `place_id` | BIGINT | no | | Lugar → `places.id` (si se borra el lugar, se borra) |
| `name` | TEXT | no | | Nombre (1–40). **Único por lugar**, sin distinguir mayúsculas |
| `sort` | INT | no | `0` | Orden en pantalla |

### `products`: productos

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `id` | BIGSERIAL | no | autoincremental | Identificador (PK) |
| `household_id` | BIGINT | no | | Hogar → `households.id` |
| `place_id` | BIGINT | sí | | Lugar → `places.id` (`NULL` = sin lugar) |
| `spot_id` | BIGINT | sí | | Ubicación → `spots.id`. Si se borra la ubicación, el producto queda en el lugar |
| `name` | TEXT | no | | Nombre (1–60). **Único por hogar**, sin distinguir mayúsculas |
| `status` | TEXT | no | `'ok'` | `ok` hay, `low` queda poco, `out` se acabó |
| `updated_by` | BIGINT | sí | | Último integrante que cambió el estado → `users.id` |
| `updated_at` | TIMESTAMPTZ | no | `now()` | Cuándo cambió el estado |

Índice: `(household_id, status)` para la lista de compras.

### `schema_migrations`: control de migraciones

| Columna | Tipo | Nulo | Por defecto | Descripción |
|---|---|---|---|---|
| `version` | TEXT | no | | Archivo de migración aplicado (PK) |
| `applied_at` | TIMESTAMPTZ | no | `now()` | Cuándo se aplicó |

Las migraciones están en `internal/db/migrations/` y se aplican en orden al arrancar la API. **Una migración ya publicada no se edita:** cualquier cambio va en una migración nueva.
