# Cómo contribuir

Estas reglas son **iguales para todos** los integrantes del equipo, sin excepciones.

## 1. Tareas

- Toda tarea parte de un issue (plantilla "Tarea") con **objetivo, criterios de aceptación verificables y alcance**. No se define por horas, sino por resultado.
- Si una tarea no se puede revisar con calma en un solo PR, se divide antes de empezar.
- Una tarea = una rama = un PR.

## 2. Ramas

Rama corta desde `main` actualizado. No hay rama `dev`.

| Prefijo | Uso | Ejemplo |
|---|---|---|
| `feat/` | Funcionalidad nueva | `feat/abrir-turno` |
| `fix/` | Corrección de error | `fix/total-con-descuento` |
| `docs/` | Documentación | `docs/adr-004-sincronizacion` |
| `chore/` | Configuración, dependencias, limpieza | `chore/actualizar-gitignore` |

Nombres en minúsculas, con guiones, cortos y descriptivos.

## 3. Commits convencionales

Formato: `tipo(alcance opcional): descripción en imperativo`

```
feat(caja): agregar apertura de turno
fix(ventas): corregir redondeo del total
docs: agregar ADR-002
chore: configurar editorconfig
```

Tipos: `feat`, `fix`, `docs`, `chore`, `refactor`, `test`.

## 4. Uso de IA

Se permite y se espera trabajar con agentes. Las reglas:

- **Quien abre el PR es responsable de cada línea**, la haya escrito él o un agente. Debe poder explicarla.
- Revisa el diff completo antes de abrir el PR. No abras PR con código que no entiendes.
- Los agentes siguen `AGENTS.md`. Un agente puede ayudar a revisar, pero **la aprobación es siempre de una persona**.
- Guía completa: `docs/ai/flujo-con-agentes.md`.

## 5. Pull requests

- PR **pequeños y enfocados**: un solo cambio, que otra persona pueda revisar bien. Con agentes se escribe rápido; lo que importa es poder revisarlo.
- Explica qué hiciste y muestra la evidencia (comandos, resultados, capturas). La plantilla es una guía corta, no un formulario.
- Se necesita **1 aprobación** de otro integrante. Nadie aprueba su propio PR.
- Solo **squash merge**. El título del PR debe ser un commit convencional (será el commit en `main`).
- Borra la rama después del merge.

## 6. Revisión

- Plazo máximo para revisar un PR: **[A ACORDAR POR EL EQUIPO]**.
- Todos revisan PR de otros, no solo escriben los suyos.
- Al revisar: ¿hace lo que dice el issue?, ¿se entiende?, ¿respeta las reglas de negocio de [AGENTS.md](AGENTS.md)?, ¿tiene tests?, ¿hay cambios fuera de alcance?
- Comentarios concretos y respetuosos, sobre el código y no sobre la persona.

## 7. Incumplimiento

Consecuencias por no respetar estas reglas: **[A ACORDAR POR EL EQUIPO]**.
