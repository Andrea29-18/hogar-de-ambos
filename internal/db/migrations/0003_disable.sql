-- Deshabilitar en lugar de borrar: una tarea o un lugar que ya no se usa se
-- oculta, pero se puede volver a activar y conserva su historial.
ALTER TABLE tasks RENAME COLUMN archived TO disabled;
ALTER TABLE places ADD COLUMN disabled BOOLEAN NOT NULL DEFAULT false;
