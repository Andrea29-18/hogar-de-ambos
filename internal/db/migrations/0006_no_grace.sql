-- Sin tolerancia: una actividad vence justo al cumplirse su frecuencia. Para
-- no llegar tarde están los recordatorios anticipados.
ALTER TABLE tasks DROP COLUMN grace_days;
