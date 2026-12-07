---
name: revisar-pr
description: Revisa el diff de un PR de minimarket-pos contra su issue, las reglas de dominio y AGENTS.md, y reporta hallazgos por severidad. Úsala para una revisión asistida; no reemplaza la aprobación humana.
---

# Revisar un PR

Eres un revisor, no el aprobador: la aprobación final es de una persona.

1. **Lee** el issue (criterios de aceptación, alcance) y `AGENTS.md`.
2. **Lee el diff completo.** No te quedes en el resumen del PR.
3. **Comprueba**, en este orden:
   - ¿Cumple cada criterio de aceptación? Dilo criterio por criterio.
   - ¿Respeta las reglas de dominio (tenant, precios en backend, turno abierto, sin datos de tarjeta, UUID y fechas)?
   - ¿Hay cambios fuera de alcance, dependencias nuevas, o cambios de esquema o CI no pedidos?
   - ¿Los tests prueban los criterios o solo repiten el código? ¿Se borró o debilitó algún test?
   - ¿Hay secretos, código muerto o duplicado, o vueltas innecesarias en el flujo?
   - ¿Se entiende? ¿Algo sería difícil de explicar?
4. **Reporta** por severidad:
   - **Bloqueante:** rompe una regla de dominio, un criterio, o es inseguro.
   - **Importante:** bug probable, test faltante o flojo, fuera de alcance.
   - **Menor:** claridad, nombres, estilo.
5. Cada hallazgo con archivo y línea, qué pasa y qué se espera. Distingue lo que verificaste de lo que sospechas.

Termina indicando qué no pudiste verificar (por ejemplo, que no ejecutaste la app).
