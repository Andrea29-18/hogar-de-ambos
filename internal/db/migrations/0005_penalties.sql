-- Penalizaciones: cuando una actividad se atrasa se restan sus puntos (el
-- doble si es diaria) a quien era responsable: la persona asignada, la que la
-- tomó o, si nadie, a todas. Se guardan como registros (y no se calculan al
-- vuelo) para que cambiar la actividad o quién la tiene no altere meses pasados.
CREATE TABLE penalties (
    id         BIGSERIAL PRIMARY KEY,
    task_id    BIGINT      NOT NULL REFERENCES tasks ON DELETE CASCADE,
    user_id    BIGINT      NOT NULL REFERENCES users ON DELETE CASCADE,
    day        DATE        NOT NULL, -- día en que venció el periodo sin hacerse
    points     INT         NOT NULL, -- puntos que se restan (positivo)
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (task_id, user_id, day)
);
CREATE INDEX penalties_user_idx ON penalties (user_id, day);

-- Último día ya revisado en busca de atrasos. Se revisa hasta "ayer", así que
-- el día en que se crea (o se reactiva) una actividad nunca penaliza.
-- Las actividades existentes empiezan a contar desde hoy, sin cobrar el pasado.
ALTER TABLE tasks ADD COLUMN penalized_until DATE NOT NULL DEFAULT CURRENT_DATE;
