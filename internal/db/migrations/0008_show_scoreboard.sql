-- Ver o no el marcador es una decisión del hogar: vale para todas las personas.
-- NULL = todavía no se decide (la app lo pregunta la primera vez que alguien
-- entra); por eso no lleva DEFAULT, ni siquiera para los hogares que ya existen.
ALTER TABLE households ADD COLUMN show_scoreboard BOOLEAN;
