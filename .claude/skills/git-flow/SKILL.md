---
name: git-flow
description: Flujo git-flow del proyecto con el plugin git-flow (AVH) para empezar y terminar features, publicar releases (bump de VERSION, CHANGELOG, tag, merge a main y develop) y hotfixes. Usar para cualquier operación de git: ramas, commits, merges, versiones o tags.
---

# git-flow

Se usa el plugin **git-flow AVH** (`git flow version`). En Windows se instala en `C:\Program Files\Git\usr\bin` con `contrib\msysgit-install.cmd "C:\Program Files\Git\usr"` del repo `petervanderdoes/gitflow-avh`.

La configuración es local de cada clon. En un clon nuevo:

```sh
git config gitflow.branch.master main
git config gitflow.branch.develop develop
git config gitflow.prefix.feature feature/
git config gitflow.prefix.bugfix bugfix/
git config gitflow.prefix.release release/
git config gitflow.prefix.hotfix hotfix/
git config gitflow.prefix.support support/
git config gitflow.prefix.versiontag v
git flow init -d
```

Para que los `finish` no abran un editor: `export GIT_MERGE_AUTOEDIT=no` (en PowerShell: `$env:GIT_MERGE_AUTOEDIT='no'`) y pasar el mensaje del tag con `-m`.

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
- Los merges a `develop` y `main` van con `--no-ff` (`git flow` lo hace en releases y hotfixes; en features hay que pasar `--no-ff`).
- Antes de cerrar una feature o un release con código: `gofmt -l .` vacío, `go vet ./...` y `go test ./...` en verde (skill `desarrollo`).
- Cada cambio visible se anota en `## [Sin publicar]` del CHANGELOG.
- Preguntar antes de hacer push si el usuario no lo pidió en esta conversación.

## Feature

```sh
git flow feature start <nombre>               # sale de develop
# ... commits ...
git flow feature finish --no-ff <nombre>      # merge --no-ff a develop y borra la rama
git push origin develop
```

`--no-ff` es necesario: sin él, una feature de un solo commit se integra con fast-forward y no queda el merge.

## Release

Versión con [SemVer](https://semver.org/lang/es/). Mientras sea `0.x`: funcionalidades nuevas → sube el MINOR (`0.2.0` → `0.3.0`); solo arreglos → sube el PATCH (`0.2.0` → `0.2.1`).

```sh
git flow release start X.Y.Z                  # sale de develop
```

1. Escribir `X.Y.Z` en el archivo `VERSION`.
2. En `CHANGELOG.md`, renombrar `## [Sin publicar]` a `## [X.Y.Z] - AAAA-MM-DD` (fecha de hoy) y dejar arriba un `## [Sin publicar]` vacío.
3. Commit: `chore: release X.Y.Z`.

```sh
GIT_MERGE_AUTOEDIT=no git flow release finish -m "vX.Y.Z" X.Y.Z
# merge a main, tag vX.Y.Z, merge a develop y borra la rama
git push origin main develop vX.Y.Z
```

## Hotfix

```sh
git flow hotfix start X.Y.Z                   # sale de main; X.Y.Z = versión actual con el PATCH +1
# arreglo + VERSION + CHANGELOG, commit "fix: ..."
GIT_MERGE_AUTOEDIT=no git flow hotfix finish -m "vX.Y.Z" X.Y.Z
git push origin main develop vX.Y.Z
```

## Sin el plugin

Si `git flow` no está disponible, lo equivalente con git normal es `git switch -c <rama> <base>` para empezar y `git merge --no-ff` + `git tag -a` + `git branch -d` para terminar.
