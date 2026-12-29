---
name: desarrollo
description: Cómo levantar, probar y revisar el proyecto (Go dentro de Docker Compose, Postgres, datos de demostración). Usar antes de correr la API, pruebas, gofmt o go vet, o cuando algo de Docker no se comporta como se espera.
---

# Desarrollo

Go **no** se ejecuta en el host. En Windows, Smart App Control bloquea los `.exe` sin firmar que genera `go run` o `go test`, así que todo corre en el contenedor `api` de `docker-compose.yml`.

## Comandos

```sh
docker compose up -d                                   # Postgres (:5433) + API (:8080) + interfaz (:5173)
docker compose run --rm api go run ./cmd/devseed       # hogar demo: ana@demo.local, beto@demo.local
docker compose run --rm api sh -c "gofmt -l . ; go vet ./... && go test -count=1 ./..."
docker compose logs api --tail 30
docker compose run --rm --no-deps web npm test         # pruebas de la interfaz
docker compose run --rm --no-deps web npm run build    # tipos + compilación
docker compose run --rm --no-deps web npx shadcn@latest add <componente>
```

Atajos: `./scripts/go.sh <args>` (Linux/macOS) y `.\scripts\go.ps1 <args>` (Windows).

## Cosas que confunden

- **`docker compose restart` no toma variables nuevas** del `docker-compose.yml`. Después de cambiar `environment:` hay que usar `docker compose up -d`, que recrea el contenedor.
- **El servidor no recarga solo.** Después de cambiar código Go: `docker compose restart api`.
- **Las migraciones se aplican al arrancar** la API o `devseed`.
- **Las pruebas de integración** usan la base `casa_test` (variable `TEST_DATABASE_URL`). Si falta la variable, se saltan en silencio: revisar con `-v` que de verdad corrieron.
- **La base `casa_test` la crea `docker/initdb/` solo cuando el volumen es nuevo.** Si falta:
  `docker compose exec -T db psql -U casa -c "CREATE DATABASE casa_test"`
- **Modo desarrollo:** sin cookie de sesión, la API actúa como `DEV_USER_EMAIL`; la interfaz sí pide login siempre (el proxy de Vite manda un `X-Dev-User` que no existe). Para hacer peticiones como otra persona, usar el header `X-Dev-User: beto@demo.local`.
- **shadcn/ui importa `cn` del paquete `cn`.** Después de agregar un componente, cambiar ese import a `@/lib/utils` y quitar el paquete (`npm uninstall cn`).

## Probar la API a mano

```sh
curl http://localhost:8080/api/tasks
curl -X POST http://localhost:8080/api/tasks/1/complete
curl "http://localhost:8080/api/pantry?q=azucar"
```
