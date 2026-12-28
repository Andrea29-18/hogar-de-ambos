-- Cada integrante elige su propio premio del mes: lo recibe si gana.
-- La tabla anterior (un premio por hogar) nunca se usó, así que se rehace.
DROP TABLE prizes;

CREATE TABLE prizes (
    user_id     BIGINT NOT NULL REFERENCES users ON DELETE CASCADE,
    month       DATE   NOT NULL, -- primer día del mes
    description TEXT   NOT NULL,
    PRIMARY KEY (user_id, month)
);
