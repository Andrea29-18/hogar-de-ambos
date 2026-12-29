# Hogar de ambos

App en equipo para las actividades de la casa: frecuencias, competencia mensual por puntos y despensa con ubicación. API en Go + PostgreSQL. Interfaz en React + TypeScript, PWA instalable (`web/`). Ver [README.md](README.md) y [CHANGELOG.md](CHANGELOG.md).

## Reglas

- **Idioma:** español en docs, comentarios, mensajes de commit y textos de la API. Los identificadores del código van en inglés.
- **Terminología:** usar los términos de [docs/diccionario-de-datos.md](docs/diccionario-de-datos.md). Se dice **"actividad"**, no "tarea", en docs e interfaz (en el código es `task`).
- **Commits:** sin `Co-Authored-By`, sin "Generated with Claude Code" ni ninguna otra atribución a Claude, tampoco en PRs ni tags. Mensajes en formato `tipo: descripción` (`feat`, `fix`, `docs`, `chore`, `refactor`, `test`).
- **Git:** seguir git-flow (skill `git-flow`). Nunca hacer commits directos a `main`.
- **CHANGELOG:** todo cambio visible se anota en `## [Sin publicar]` en el mismo commit.
- **Base de datos:** las migraciones publicadas no se editan; los cambios van en una nueva (skill `nueva-migracion`). Cambiar el esquema obliga a actualizar el diccionario de datos.
- **Repo público:** nada personal en código, seeds ni docs, y nunca credenciales (usar `.env`, que está ignorado).

## Desarrollo

Go corre dentro de Docker (skill `desarrollo`):

```sh
docker compose up -d                          # Postgres + API en :8080 + interfaz en :5173
docker compose run --rm api go test ./...     # pruebas (incluye integración)
```

Antes de cada commit con código: `gofmt -l .` vacío, `go vet ./...` y `go test ./...` en verde. Si cambia `web/`: `npm test` y `npm run build` en el servicio `web`.

## Arquitectura

`httpapi` (HTTP) → `store` (único paquete con SQL) → PostgreSQL; `schedule` y `auth` son dominio puro y no dependen de nada del proyecto. No agregar interfaces "por si acaso".

`web/`: `lib` (cliente de la API y reglas puras) ← `components` ← `pages`. Colores solo con las variables de `web/src/theme.css`, nunca fijos en los componentes. Antes de crear o cambiar una pantalla, leer [web/DESIGN.md](web/DESIGN.md).

## Retomar

En una conversación nueva, o si se compactó el chat, usar `/retomar` para recuperar el contexto.
