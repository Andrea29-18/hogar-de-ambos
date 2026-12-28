#!/bin/sh
# Corre cualquier comando de Go dentro de Docker, con acceso a la base de datos.
# Ejemplos:  ./scripts/go.sh test ./...
#            ./scripts/go.sh run ./cmd/devseed
exec docker compose run --rm api go "$@"
