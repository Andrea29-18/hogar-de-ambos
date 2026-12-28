---
name: git-flow
description: Flujo git-flow del proyecto con git normal (sin el plugin) para empezar y terminar features, publicar releases (bump de VERSION, CHANGELOG, tag, merge a main y develop) y hotfixes. Usar para cualquier operación de git: ramas, commits, merges, versiones o tags.
---

# git-flow con git normal

El plugin `git flow` no está instalado: se hace lo mismo con comandos de git para que cada paso se vea.

## Ramas

| Rama | Sale de | Vuelve a | Para qué |
|---|---|---|---|
| `main` | — | — | Solo versiones publicadas, cada una con tag `vX.Y.Z` |
| `develop` | `main` | — | Integración de lo que irá en la próxima versión |
| `feature/<nombre>` | `develop` | `develop` | Una funcionalidad o cambio |
| `release/<X.Y.Z>` | `develop` | `main` y `develop` | Preparar una versión |
| `hotfix/<X.Y.Z>` | `main` | `main` y `develop` | Arreglo urgente en producción |

Nombres en minúsculas con guiones: `feature/login-con-sesiones`.

## Reglas

- **Nunca** agregar `Co-Authored-By` ni ninguna atribución a Claude en commits, tags o PRs.
- Mensajes: `tipo: descripción` en español (`feat`, `fix`, `docs`, `chore`, `refactor`, `test`).
- Los merges a `develop` y `main` van con `--no-ff`, para que quede registrado de qué rama vino cada cambio.
- Antes de cerrar una feature o un release con código: `gofmt -l .` vacío, `go vet ./...` y `go test ./...` en verde (skill `desarrollo`).
- Cada cambio visible se anota en `## [Sin publicar]` del CHANGELOG.
- Preguntar antes de hacer push si el usuario no lo pidió en esta conversación.

## Feature

```sh
git switch -c feature/<nombre> develop        # empezar
# ... commits ...
git switch develop                            # terminar
git merge --no-ff feature/<nombre> -m "Merge branch 'feature/<nombre>' into develop"
git branch -d feature/<nombre>
git push origin develop
```

## Release

Versión con [SemVer](https://semver.org/lang/es/). Mientras sea `0.x`: funcionalidades nuevas → sube el MINOR (`0.2.0` → `0.3.0`); solo arreglos → sube el PATCH (`0.2.0` → `0.2.1`).

```sh
git switch -c release/X.Y.Z develop
```

1. Escribir `X.Y.Z` en el archivo `VERSION`.
2. En `CHANGELOG.md`, renombrar `## [Sin publicar]` a `## [X.Y.Z] - AAAA-MM-DD` (fecha de hoy) y dejar arriba un `## [Sin publicar]` vacío.
3. Commit: `chore: release X.Y.Z`.

```sh
git switch main
git merge --no-ff release/X.Y.Z -m "Merge branch 'release/X.Y.Z'"
git tag -a vX.Y.Z -m "vX.Y.Z"
git switch develop
git merge --no-ff release/X.Y.Z -m "Merge branch 'release/X.Y.Z' into develop"
git branch -d release/X.Y.Z
git push origin main develop vX.Y.Z
```

## Hotfix

```sh
git switch -c hotfix/X.Y.Z main               # X.Y.Z = versión actual con el PATCH +1
# arreglo + VERSION + CHANGELOG, commit "fix: ..."
```

Se termina igual que un release, pero cambiando `release/` por `hotfix/`: merge a `main`, tag, merge a `develop` y borrar la rama.
