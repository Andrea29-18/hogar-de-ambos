-- Evita duplicados: no puede haber dos "Arroz" en la casa, ni dos "Refri",
-- ni dos "Puerta" dentro del mismo lugar. lower() ignora mayúsculas.
CREATE UNIQUE INDEX products_name_uniq ON products (household_id, lower(name));
CREATE UNIQUE INDEX places_name_uniq   ON places   (household_id, lower(name));
CREATE UNIQUE INDEX spots_name_uniq    ON spots    (place_id, lower(name));
