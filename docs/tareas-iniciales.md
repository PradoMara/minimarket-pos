# Tareas iniciales

Cada tarea se crea como issue (plantilla "Tarea") con criterios de aceptación verificables y se cierra con un PR enfocado, fácil de revisar. Se definen por resultado, no por horas. Si una tarea no cabe en un PR revisable, se divide. Pueden hacerla personas o agentes, siempre con revisión humana (ver `docs/ai/flujo-con-agentes.md`).

## T-01 Prueba de humo: Wails + React + SQLite en Windows

Crear una app mínima (rama `chore/prueba-humo-windows`) que abra una ventana con React y lea/escriba una fila en SQLite.

- [ ] Compila y abre en Windows.
- [ ] Guarda un registro en SQLite y lo muestra en pantalla tras reiniciar la app.
- [ ] Se anotan versiones usadas, pasos y problemas en el PR.

## T-02 Prueba de humo: Wails + React + SQLite en Linux

Igual que T-01, en Linux.

- [ ] Compila y abre en Linux (anotar distribución y versión de WebKitGTK).
- [ ] Mismo criterio de lectura/escritura que T-01.

## T-03 Decidir versión de Wails

Con los resultados de T-01 y T-02, comparar v2 (estable) y v3.

- [ ] Tabla corta de pros y contras.
- [ ] ADR-001 actualizado con la versión elegida (sin `[POR CONFIRMAR]` en ese punto).

## T-04 Definir equipo de referencia

Definir el PC mínimo contra el que se miden los requisitos no funcionales (ejemplo: PC con 4 GB de RAM).

- [ ] Documento en `docs/requisitos/` con RAM, CPU, disco, resolución y sistemas operativos.
- [ ] Aprobado por el equipo en el PR.

## T-05 Alcance del MVP

- [ ] Lista de funcionalidades que entran y que NO entran en el MVP, en `docs/requisitos/alcance-mvp.md`.
- [ ] Cada funcionalidad en una línea, sin detalle técnico.

## T-06 Requisitos funcionales

- [ ] `docs/requisitos/funcionales.md` con requisitos numerados (RF-01, RF-02...) solo del alcance del MVP.
- [ ] Cada requisito es verificable (se puede decir si se cumple o no).

## T-07 Requisitos no funcionales

- [ ] `docs/requisitos/no-funcionales.md` con requisitos numerados (RNF-01...) medidos contra el equipo de referencia (T-04).
- [ ] Incluye al menos: rendimiento, funcionamiento offline, consumo de memoria y plataformas.

## T-08 Adaptar documentos de referencia legacy

Una tarea (issue) **por documento** de `docs/referencia-legacy/`. Para cada uno:

- [ ] Se reescribe en su carpeta definitiva (`docs/reglas-negocio/`, `docs/dominio/`, `docs/requisitos/`...) según el diseño offline-first y monolito modular.
- [ ] Sin referencias a microservicios, Kafka, Kong, Kubernetes ni base por servicio.
- [ ] Lo que no esté decidido queda como `[POR CONFIRMAR]`.
- [ ] El documento legacy se marca como adaptado en `docs/referencia-legacy/README.md`.

## T-09 Validar reglas y skills de agentes con una tarea real

Probar `AGENTS.md`, las skills de `.agents/skills/` y el flujo de `docs/ai/` con una tarea pequeña real (por ejemplo, T-01), y ajustarlos según lo que falle.

- [ ] Un agente implementa la tarea siguiendo `implementar-tarea`; otra persona revisa el diff completo.
- [ ] Se anotan los errores que cometió el agente y qué regla o skill faltaba.
- [ ] `AGENTS.md` y las skills quedan ajustados con lo aprendido (en un PR).

## T-10 Acordar reglas del equipo

- [ ] Plazo máximo de revisión de PR definido en `CONTRIBUTING.md`.
- [ ] Consecuencias por incumplimiento definidas en `CONTRIBUTING.md`, aceptadas por todos.
- [ ] Herramientas y modelos de IA permitidos anotados en ADR-003.
