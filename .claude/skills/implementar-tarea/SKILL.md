---
name: implementar-tarea
description: Implementa una tarea de minimarket-pos de principio a fin, desde el issue hasta un PR enfocado. Úsala cuando se te asigne un issue o se pida implementar una tarea.
---

# Implementar una tarea

1. **Lee** `AGENTS.md`, el issue completo (objetivo, criterios de aceptación, alcance, archivos permitidos) y los documentos que enlaza.
2. **Verifica que puedes cumplirlo.** Si la tarea es ambigua, contradice un ADR o exige algo de la lista "Cuándo debes parar y preguntar" de `AGENTS.md`, para y pregunta antes de escribir código.
3. **Rama** desde `main` actualizado: `feat/`, `fix/`, `docs/` o `chore/` + nombre corto.
4. **Plan breve** (3 a 6 líneas): qué archivos tocarás y cómo comprobarás cada criterio. Si el plan sale fuera del alcance, para y pregunta.
5. **Implementa lo mínimo** siguiendo la skill `ponytail`. Nada fuera de alcance, aunque sea mejorable.
6. **Tests** para la lógica no trivial (skill `escribir-tests`). Que prueben los criterios del issue.
7. **Verifica de verdad:** ejecuta tests, linter y tipos. Revisa tu propio diff completo antes de entregar.
8. **PR** con la plantilla: qué hace, cómo se probó (lo que realmente ejecutaste), qué partes generaste, y qué no pudiste verificar. Commits convencionales.

No hagas push a `main`, no agregues dependencias sin aprobación, no commitees secretos. Nunca digas "debería funcionar" sin haberlo ejecutado.
