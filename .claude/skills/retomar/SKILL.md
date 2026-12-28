---
name: retomar
description: Recupera el contexto completo del proyecto al empezar una conversación nueva o después de que se compacte el chat. Lee reglas, CHANGELOG, documentación, estado de git y memoria, y resume dónde vamos y qué sigue.
disable-model-invocation: true
---

# Retomar el proyecto

Objetivo: ponerte al día sin preguntarle nada al usuario y terminar con un resumen corto del estado y del siguiente paso.

## 1. Leer, en este orden

1. `CLAUDE.md`: reglas del proyecto (idioma, terminología, commits sin atribución, git-flow, CHANGELOG, migraciones, repo público).
2. `CHANGELOG.md`: sobre todo **Pendiente para el MVP**, **Ideas para después del MVP** y **[Sin publicar]**. Es la lista de trabajo.
3. `README.md`: stack, cómo levantar el proyecto y tablas de la API.
4. `docs/diccionario-de-datos.md`: términos oficiales y esquema de la base.
5. Las skills de `.claude/skills/` (`git-flow`, `desarrollo`, `nueva-migracion`): cómo se trabaja aquí.
6. La memoria del proyecto (`MEMORY.md` y los archivos que enlaza), si existe.

## 2. Ver el estado real

```sh
git status --short
git branch -a
git log --oneline --graph -15 --all
git tag --sort=-v:refname | head -5
cat VERSION
ls internal/db/migrations
docker compose ps
```

Fíjate en: rama actual, features sin terminar (ramas `feature/*` sin merge a `develop`), cambios sin commit, si `develop` va adelante de `main` y la última migración.

## 3. Responder al usuario

En español, breve:

- **Dónde estamos:** versión publicada, rama actual y qué hay en `[Sin publicar]`.
- **Trabajo a medias:** ramas abiertas o cambios sin commit, si hay.
- **Siguiente paso:** el primer punto de "Pendiente para el MVP" que no esté hecho, o lo que se estaba haciendo en la rama abierta.
- Pregunta solo si hay algo que de verdad no se pueda deducir.

No hagas cambios en este paso: solo lee y resume.
