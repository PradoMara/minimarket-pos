# AGENTS.md

Guía para personas y agentes de IA que trabajan en este repo. Si algo de aquí choca con lo que pide una tarea, **para y pregunta**.

## Proyecto

minimarket-pos: POS y gestión de inventario para comercios chilenos de venta y almacén: minimarkets, almacenes, ferreterías y supermercados.
App de escritorio para Windows y Linux, ligera, pensada para PCs viejos y nuevos.
Offline-first: la venta funciona siempre contra SQLite local. La nube llega en fase 2.

## Stack

- Escritorio: Wails ([POR CONFIRMAR] v2 o v3) + React + TypeScript + Tailwind (Vite).
- Local: SQLite. Nube (fase 2): Go, monolito modular, + PostgreSQL.
- Solo dos lenguajes: Go y TypeScript. Sin microservicios, Kafka, Kong ni Kubernetes.

Decisiones: `docs/adr/`. Los archivos de `docs/referencia-legacy/` NO son fuente de verdad.

## Cómo trabajamos

Desarrollamos con agentes de IA y supervisión humana (ADR-003). Los agentes escriben; las personas definen la tarea, revisan el diff, prueban y aprueban. El cuello de botella es la revisión humana, no escribir código. Por eso: tareas con resultado y criterios claros, PR enfocados y fáciles de revisar, y tests. Detalle: `docs/ai/flujo-con-agentes.md`.

## Reglas de dominio (no se negocian)

1. **Aislamiento por tenant:** todo dato pertenece a un tenant; ninguna consulta lee ni escribe datos de otro tenant.
2. **Precios e impuestos los calcula el backend** (Go), nunca la UI. La UI solo muestra lo que recibe.
3. **Venta solo con turno abierto:** sin turno de caja abierto no se puede registrar una venta.
4. **Sin datos de tarjeta en el cliente:** nunca PAN ni CVV.
5. **Datos sincronizables:** IDs UUID generados en el cliente y fecha de modificación en cada registro (ADR-002).

## Cómo escribir código

- Usa la skill **ponytail**: mínimo código, flujos fáciles de seguir (UI → handler → servicio → repositorio → SQLite), sin código muerto ni duplicado.
- Cambios enfocados en la tarea. No refactorices ni "mejores" cosas fuera de alcance.
- No inventes requisitos, versiones, datos ni decisiones: lo no confirmado se marca `[POR CONFIRMAR]` y se pregunta.

## Qué puedes hacer sin pedir permiso

- Trabajar en tu rama (`feat/`, `fix/`, `docs/`, `chore/`) y abrir un PR hacia `main`.
- Escribir y ejecutar tests, linters y chequeos de tipos.
- Leer cualquier archivo del repo.

## Cuándo debes parar y preguntar

- Cambios de arquitectura, de esquema de datos o de reglas de negocio.
- Agregar, quitar o actualizar dependencias.
- Borrar archivos o reescribir en masa.
- Tocar CI, `.github/`, ramas protegidas o configuración del repo.
- La tarea es ambigua, contradice un ADR o no se puede cumplir con el alcance dado.

## Nunca

- Push directo a `main`, ni `--force`.
- Commitear secretos, `.env` ni credenciales.
- Dar por hecho algo que no ejecutaste. Si no pudiste verificarlo, dilo.
- Debilitar o borrar un test para que pase.

## Definición de terminado

Una tarea está terminada cuando:

- [ ] Cumple todos los criterios de aceptación del issue.
- [ ] La lógica no trivial tiene tests, y pasan tests, linter y tipos.
- [ ] El diff es pequeño y está dentro del alcance.
- [ ] Respeta las reglas de dominio de arriba.
- [ ] El PR resume qué cambió, qué se ejecutó de verdad y qué quedó sin verificar.

## Flujo de trabajo

- Rama corta por tarea desde `main`. Sin rama `dev`.
- Commits convencionales (`feat: ...`, `fix: ...`).
- PR obligatorio con 1 aprobación **humana**. Solo squash merge. Detalle: `CONTRIBUTING.md`.

## Skills (`.agents/skills/`, copia en `.claude/skills/` con `scripts/sync-skills.sh`)

- `ponytail`: estilo de código mínimo.
- `implementar-tarea`: de issue a PR.
- `escribir-tests`: qué probar y cómo.
- `revisar-pr`: revisión de un diff.
- `reportar-bug`: formato de reporte.

Reportes de bugs y QA: formatos en `docs/ai/`.
