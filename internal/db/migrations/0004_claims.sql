-- "Tomar" una actividad: quien la toma se compromete a hacerla y no la puede
-- soltar. El compromiso dura hasta que alguien la hace (una completion
-- posterior a claimed_at); si ese "Hecho" se deshace, vuelve a contar.
-- Así no hace falta borrar el claim al completar.
ALTER TABLE tasks
    ADD COLUMN claimed_by BIGINT REFERENCES users ON DELETE SET NULL,
    ADD COLUMN claimed_at TIMESTAMPTZ;
