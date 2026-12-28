# Corre cualquier comando de Go dentro de Docker, con acceso a la base de datos.
# Ejemplos:  .\scripts\go.ps1 test ./...
#            .\scripts\go.ps1 run ./cmd/devseed
docker compose run --rm api go @args
