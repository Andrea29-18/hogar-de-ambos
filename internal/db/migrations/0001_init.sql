-- Un "hogar" agrupa a las personas que comparten tareas y despensa.
CREATE TABLE households (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    household_id  BIGINT      NOT NULL REFERENCES households ON DELETE CASCADE,
    name          TEXT        NOT NULL,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Guardamos el hash del token, nunca el token en claro.
CREATE TABLE sessions (
    token_hash BYTEA       PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);

-- ── Tareas ────────────────────────────────────────────────────────────
CREATE TABLE tasks (
    id            BIGSERIAL PRIMARY KEY,
    household_id  BIGINT  NOT NULL REFERENCES households ON DELETE CASCADE,
    name          TEXT    NOT NULL,
    instructions  TEXT    NOT NULL DEFAULT '',          -- "cómo se limpia"
    points        INT     NOT NULL DEFAULT 1 CHECK (points BETWEEN 1 AND 10),
    schedule_kind TEXT    NOT NULL CHECK (schedule_kind IN ('interval','times_per_day','windows','on_demand')),
    every_days    INT     CHECK (every_days > 0),       -- interval
    grace_days    INT     NOT NULL DEFAULT 0,           -- interval
    times_per_day INT     CHECK (times_per_day > 0),    -- times_per_day
    windows       JSONB,                                -- windows: [[1,2,3,4,5],[6,0]] (0 = domingo)
    assigned_to   BIGINT  REFERENCES users ON DELETE SET NULL, -- ej. "su cuarto"
    archived      BOOLEAN NOT NULL DEFAULT false,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Cada vez que alguien hace una tarea. Guardamos los puntos del momento,
-- así cambiar el valor de una tarea no altera meses pasados.
CREATE TABLE completions (
    id      BIGSERIAL PRIMARY KEY,
    task_id BIGINT      NOT NULL REFERENCES tasks ON DELETE CASCADE,
    user_id BIGINT      NOT NULL REFERENCES users ON DELETE CASCADE,
    points  INT         NOT NULL,
    done_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX completions_task_idx ON completions (task_id, done_at DESC);
CREATE INDEX completions_user_idx ON completions (user_id, done_at);

-- Premio editable de la competencia mensual. month = primer día del mes.
CREATE TABLE prizes (
    household_id BIGINT NOT NULL REFERENCES households ON DELETE CASCADE,
    month        DATE   NOT NULL,
    description  TEXT   NOT NULL,
    PRIMARY KEY (household_id, month)
);

-- ── Despensa ──────────────────────────────────────────────────────────
-- Lugar (Alacena, Refri...) → ubicación (repisa de arriba...) → producto.
CREATE TABLE places (
    id           BIGSERIAL PRIMARY KEY,
    household_id BIGINT NOT NULL REFERENCES households ON DELETE CASCADE,
    name         TEXT   NOT NULL,
    description  TEXT   NOT NULL DEFAULT '',
    sort         INT    NOT NULL DEFAULT 0
);

CREATE TABLE spots (
    id       BIGSERIAL PRIMARY KEY,
    place_id BIGINT NOT NULL REFERENCES places ON DELETE CASCADE,
    name     TEXT   NOT NULL,
    sort     INT    NOT NULL DEFAULT 0
);

CREATE TABLE products (
    id           BIGSERIAL PRIMARY KEY,
    household_id BIGINT NOT NULL REFERENCES households ON DELETE CASCADE,
    place_id     BIGINT REFERENCES places ON DELETE SET NULL,
    spot_id      BIGINT REFERENCES spots  ON DELETE SET NULL,
    name         TEXT   NOT NULL,
    status       TEXT   NOT NULL DEFAULT 'ok' CHECK (status IN ('ok','low','out')),
    updated_by   BIGINT REFERENCES users ON DELETE SET NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX products_household_idx ON products (household_id, status);
