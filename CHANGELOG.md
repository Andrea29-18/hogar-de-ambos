# Changelog

Todos los cambios importantes del proyecto. Formato basado en
[Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versiones con
[SemVer](https://semver.org/lang/es/).

## Pendiente para el MVP

- **Notificaciones push** (Android):
  - Diario a las 6:00: las actividades del día.
  - Domingo a las 12:00: las actividades de la semana.
  - Diario a las 20:00: recordatorio si quedó algo pendiente del día.
  - Aviso anticipado: "en 3 días toca…", para las actividades de cada N días (como no hay tolerancia, sirve para planearlas).
  - "Se acabó un producto": aviso a la otra persona cuando alguien marca un producto como agotado.
  - Día 1 de cada mes: cierre del mes con quién ganó y su premio.
- **Despliegue:** API en Render y PostgreSQL en Neon (planes gratuitos); avisos programados con GitHub Actions.

## Ideas para después del MVP

- App nativa (por ejemplo, con Capacitor).
- Cantidades y fechas de caducidad en la despensa.
- Correo como canal extra de avisos.
- Dominio propio.
- Reasignar una actividad atrasada 3 periodos a quien menos actividades lleva en el mes, para "apoyarla".

## [Sin publicar]

## [0.4.0] - 2026-12-29

### Agregado

- **Decidir si se ve el marcador:** es una decisión del hogar y vale para todas las personas. `GET /api/household` da `show_scoreboard` (`null` = todavía no se decide) y `PUT /api/household/scoreboard` la cambia. Los puntos se cuentan igual. Migración `0008_show_scoreboard`.
- **Interfaz web** en `web/` (React + TypeScript, Vite, Tailwind CSS y shadcn/ui), pensada primero para el celular y en colores claros. Usa Node 26 (LTS) dentro de Docker. Corre con Docker Compose en `http://localhost:5173`.
- Pantallas de login y de configuración (marcador y cerrar sesión).
- Pantalla **"Hoy"**: lista compacta por estado, con las que valen más puntos primero y más grandes; el color de la ficha dice de quién es cada una (libre, tuya o de tu rival) y al tocarla se ven sus instrucciones. Se puede marcar como hecha (con "Deshacer" durante 10 segundos), tomar ("Yo me encargo", con confirmación) y robar las que le tocan a otra persona.
- **Marcador en vivo** en "Hoy": puntos de cada quien, quién va ganando, días que quedan y tu premio. Al hacer una actividad su ficha vuela al marcador, que te sigue en pequeño al bajar por la lista. La primera vez que alguien entra, la app pregunta si el hogar lo quiere ver; después se cambia en **Configuración**, para todas las personas.
- Pantalla **"Competencia"**: elegir tu premio de este mes y del siguiente, ver el de la otra persona y los meses ganados de cada año.
- **Crear, editar y deshabilitar actividades** desde la interfaz; las deshabilitadas se reactivan en Configuración. `GET /api/household` ahora incluye `members`.
- Pantalla **"Despensa"**: productos por lugar con buscador, su estado (hay, queda poco, se acabó) y la lista **"Por comprar"**; agregar, editar y borrar productos, y administrar lugares y ubicaciones.
- **Cambiar la contraseña** desde Configuración.
- **Instalable como app (PWA):** manifiesto, íconos y service worker; abre aunque no haya conexión (los datos sí la necesitan). Para instalarla en el celular hace falta HTTPS, es decir, el despliegue.
- Barra de navegación inferior.
- Identidad visual documentada en `web/DESIGN.md`.
- Dependencias de la interfaz protegidas (`web/.npmrc`): no ejecutan scripts al instalarse y solo se aceptan versiones con al menos 7 días publicadas.
- Tema personalizable: colores, tipografía y esquinas se cambian en `web/src/theme.css`.

### Corregido

- La caché de Go en Docker Compose apuntaba a una carpeta equivocada: cada comando volvía a descargar y compilar todo.

## [0.3.0] - 2026-12-28

### Cambiado

- **Sin tolerancia:** se quitó `grace_days`. Una actividad de "cada N días" vence justo a los N días y al día siguiente ya está atrasada (y penaliza). "Lavar ropa" queda cada 3 días. Migración `0006_no_grace`.
- Una actividad de "cada N días" que nunca se ha hecho pasa a "atrasada" cuando se cumple un periodo desde que se creó.
- Los mensajes de error de la API dicen "actividad" en lugar de "tarea".
- Sin `DEV_USER_EMAIL`, todas las rutas `/api/*` piden sesión. El modo desarrollo solo se usa cuando no hay cookie.

### Agregado

- **Competencia mensual:** `GET /api/scoreboard?month=AAAA-MM` da el marcador (puntos ganados, penalizaciones, total, premio y resultado de cada quien); `PUT /api/me/prize` elige el premio propio para este mes o el siguiente; `GET /api/history?year=AAAA` da los meses cerrados y cuántos ganó, perdió y empató cada quien. Migración `0007_prizes_per_user` (un premio por integrante).
- **Penalizaciones por actividades atrasadas:** cuando vence un periodo sin hacerse se restan los puntos de la actividad (el doble si es diaria), y otra vez por cada periodo más. Se le cobran a la persona asignada, a la que la tomó o, si nadie, a todas. Hacerla antes de tiempo nunca penaliza, y el día en que se crea o se reactiva tampoco; deshacer un "hecho" vuelve a revisar ese día. Se revisan solas al consultar (`GET /api/tasks`, `GET /api/penalties?month=AAAA-MM`). Migración `0005_penalties`.
- **Tomar actividades:** `POST /api/tasks/{id}/claim` ("yo me encargo"). No se puede soltar: dura hasta que alguien la hace (si otra persona se la roba, deja de contar; si se deshace ese "hecho", vuelve). No se pueden tomar las asignadas, las que ya tomó otra persona ni las ya hechas en el periodo (`409`). Las actividades traen `claimed_by`. Migración `0004_claims`.
- **Login con sesión en cookie:** `POST /api/login`, `POST /api/logout` y `PUT /api/me/password` (pide la contraseña actual y cierra las sesiones de los demás dispositivos). Contraseñas con bcrypt; la sesión dura 90 días y se renueva con el uso; 5 intentos fallidos por correo bloquean el login 15 minutos.
- Comando `cmd/admin` para crear un hogar con sus cuentas (`hogar`) y restablecer contraseñas (`contrasena`); imprime contraseñas temporales. No hay registro abierto.
- Las cuentas de demostración (`devseed`) tienen la contraseña `demo-1234`.
- Skill `/retomar` en `.claude/skills/` para recuperar el contexto del proyecto en una conversación nueva.
- git-flow AVH instalado y configurado (`main`, `develop`, prefijos estándar y tags `v`); la skill `git-flow` ahora usa sus comandos.

## [0.2.0] - 2026-12-28

### Cambiado

- Las actividades y los lugares de la despensa ya no se borran: se **deshabilitan** y se pueden reactivar (`PUT .../enabled`). Se conserva su historial y sus puntos. Reemplaza a `DELETE /api/tasks/{id}` y `DELETE /api/places/{id}`.
- Los productos de un lugar deshabilitado aparecen en `unplaced` indicando dónde estaban, y vuelven a su lugar al reactivarlo.
- "Trapear la casa" pasa a ser diario en las actividades iniciales.

### Agregado

- Diccionario de datos (`docs/diccionario-de-datos.md`): glosario, diagrama entidad-relación y descripción de cada tabla. El término oficial es "actividad".
- Archivo `VERSION`; la versión aparece en `GET /healthz` y en el log de arranque.
- `CLAUDE.md` y skills del proyecto en `.claude/skills/`: `git-flow`, `desarrollo` y `nueva-migracion`.
- `GET /api/tasks?disabled=1` para ver las actividades deshabilitadas, y `disabled_places` en la respuesta de la despensa.
- Pruebas de "robar" actividades: quien hace una actividad asignada a otra persona se lleva los puntos.

## [0.1.0] - 2026-12-28

### Agregado

- Esqueleto de la API en Go (`net/http` + `pgx`), configuración por variables de entorno y apagado ordenado.
- Esquema de PostgreSQL con migraciones embebidas: hogares, usuarios, sesiones, tareas, registros de tareas hechas, premios, lugares, ubicaciones y productos.
- Lógica de frecuencias (`internal/schedule`): cada N días con tolerancia, N veces al día, ventanas de días de la semana y a demanda.
- API de tareas: listar con el estado de hoy, crear, editar, archivar, marcar como hecha (sin duplicar puntos en el mismo periodo) y deshacer en las primeras 24 h.
- API de despensa: lugares, ubicaciones y productos con estado (hay / queda poco / se acabó), búsqueda sin acentos y lista de compras agrupada por lugar.
- Tareas y lugares iniciales para un hogar nuevo, y comando `devseed` con un hogar de demostración.
- Entorno de desarrollo con Docker Compose; pruebas unitarias y de integración contra Postgres.
