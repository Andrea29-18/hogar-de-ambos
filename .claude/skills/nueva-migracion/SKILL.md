---
name: nueva-migracion
description: Pasos para cambiar el esquema de PostgreSQL (nueva migración SQL, diccionario de datos, código del store y pruebas). Usar siempre que haya que agregar o cambiar tablas, columnas, índices o restricciones.
---

# Nueva migración

1. **No editar** ninguna migración que ya esté en `main` o `develop`. Se crea una nueva:
   `internal/db/migrations/NNNN_descripcion.sql`, con el número siguiente de 4 dígitos (`0004_...`). Se aplican en orden alfabético.
2. Empezar el archivo con un comentario en español que explique **por qué** existe el cambio.
3. Cada migración corre en su propia transacción. No usar `CREATE INDEX CONCURRENTLY` ni nada que no funcione dentro de una transacción.
4. Pensar en los datos existentes: una columna `NOT NULL` nueva necesita `DEFAULT` o un `UPDATE` previo.
5. Actualizar en el **mismo commit**:
   - `docs/diccionario-de-datos.md`: glosario, diagrama mermaid y la tabla de columnas.
   - El código de `internal/store` que lee o escribe esas columnas.
   - `CHANGELOG.md`, en `## [Sin publicar]`.
6. Verificar (skill `desarrollo`): `docker compose restart api` aplica la migración; luego `go test -count=1 ./...`.

Convenciones del esquema:
- PK `id BIGSERIAL`.
- FK con `ON DELETE` explícito.
- Fechas en `TIMESTAMPTZ`.
- Los textos de los usuarios son `TEXT` y su largo se valida en Go.
- Los valores de "enum" son `TEXT` con un `CHECK`.
- La unicidad que no distingue mayúsculas se hace con un índice sobre `lower(columna)`.
- Las cosas que el usuario quiera "borrar" se **deshabilitan** (`disabled BOOLEAN NOT NULL DEFAULT false`) en lugar de borrarse.
