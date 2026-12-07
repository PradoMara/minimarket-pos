#!/usr/bin/env bash
# Copia .agents/skills/ (fuente) a .claude/skills/ (Claude Code).
# No borra skills eliminadas de la fuente: bórralas a mano en .claude/skills/.
set -euo pipefail
cd "$(dirname "$0")/.."
for dir in .agents/skills/*/; do
  name="$(basename "$dir")"
  mkdir -p ".claude/skills/$name"
  cp -R "$dir." ".claude/skills/$name/"
done
echo "Skills sincronizadas en .claude/skills/"
