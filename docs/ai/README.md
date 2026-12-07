# Trabajo con agentes de IA

| Documento | Contenido |
|---|---|
| [flujo-con-agentes.md](flujo-con-agentes.md) | Cómo se delega una tarea y cómo se supervisa |
| [formato-reporte-bug.md](formato-reporte-bug.md) | Plantilla para reportar bugs |
| [formato-reporte-qa.md](formato-reporte-qa.md) | Plantilla para dejar evidencia de pruebas |

Reglas para los agentes: [AGENTS.md](../../AGENTS.md). Decisión de fondo: [ADR-003](../adr/ADR-003-desarrollo-con-agentes.md).

## Skills

Las skills viven en `.agents/skills/` (fuente) y se copian a `.claude/skills/` para Claude Code con:

```bash
scripts/sync-skills.sh
```

Si editas una skill, edítala en `.agents/skills/` y vuelve a ejecutar el script. Las skills son cortas a propósito: se ajustan con el uso, cuando veamos qué errores repite un agente.
