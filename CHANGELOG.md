# Changelog

Todos los cambios importantes del proyecto. Formato basado en
[Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versiones con
[SemVer](https://semver.org/lang/es/).

## Pendiente para el MVP

- **Login:** las cuentas se crean a mano con un comando; cada persona puede cambiar su contraseña después de entrar. Sin registro abierto.
- **Competencia mensual:** puntos por persona; cada quien define su propio premio si gana; historial de meses ganados, perdidos y empatados (resumen anual tipo "wrapped").
- **Marcador en vivo** que cada quien puede ocultar o mostrar en la interfaz.
- **Robar tareas:** cualquiera puede hacer una tarea asignada a otra persona y se lleva los puntos. *(La API ya lo permite; falta mostrarlo en la interfaz.)*
- **Tomar tareas:** una tarea sin asignar se puede "tomar". Una vez tomada no se puede soltar, para no esquivar la penalización.
- **Penalización por tareas atrasadas:** si la tarea estaba asignada o tomada, se penaliza solo a esa persona; si nadie la tomó, se penaliza a todas.
- **La frecuencia es el mínimo:** hacer una tarea antes de tiempo no penaliza, y se puede hacer las veces que se quiera.
- **Interfaz web instalable (PWA)** en el celular, sin tienda de apps.
- **Notificaciones push** (Android):
  - Diario a las 6:00: las tareas del día.
  - Domingo a las 12:00: las tareas semanales.
- **Despliegue:** API en Render y PostgreSQL en Neon (planes gratuitos); avisos programados con GitHub Actions.

## Por definir

- Cuánto resta la penalización (¿los puntos de la tarea?) y cada cuándo (¿una vez, o cada periodo que pasa sin hacerse?).
- Si "tomar" una tarea dura solo hasta hacerla o es permanente.

## Ideas para después del MVP

- App nativa (por ejemplo, con Capacitor).
- Cantidades y fechas de caducidad en la despensa.
- Correo como canal extra de avisos.
- Dominio propio.

## [Sin publicar]

### Cambiado

- Las tareas y los lugares de la despensa ya no se borran: se **deshabilitan** y se pueden reactivar (`PUT .../enabled`). Se conserva su historial y sus puntos. Reemplaza a `DELETE /api/tasks/{id}` y `DELETE /api/places/{id}`.
- Los productos de un lugar deshabilitado aparecen en `unplaced` indicando dónde estaban, y vuelven a su lugar al reactivarlo.
- "Trapear la casa" pasa a ser diario en las tareas iniciales.

### Agregado

- `GET /api/tasks?disabled=1` para ver las tareas deshabilitadas, y `disabled_places` en la respuesta de la despensa.
- Pruebas de "robar" tareas: quien hace una tarea asignada a otra persona se lleva los puntos.

## [0.1.0] - 2026-12-28

### Agregado

- Esqueleto de la API en Go (`net/http` + `pgx`), configuración por variables de entorno y apagado ordenado.
- Esquema de PostgreSQL con migraciones embebidas: hogares, usuarios, sesiones, tareas, registros de tareas hechas, premios, lugares, ubicaciones y productos.
- Lógica de frecuencias (`internal/schedule`): cada N días con tolerancia, N veces al día, ventanas de días de la semana y a demanda.
- API de tareas: listar con el estado de hoy, crear, editar, archivar, marcar como hecha (sin duplicar puntos en el mismo periodo) y deshacer en las primeras 24 h.
- API de despensa: lugares, ubicaciones y productos con estado (hay / queda poco / se acabó), búsqueda sin acentos y lista de compras agrupada por lugar.
- Tareas y lugares iniciales para un hogar nuevo, y comando `devseed` con un hogar de demostración.
- Entorno de desarrollo con Docker Compose; pruebas unitarias y de integración contra Postgres.
