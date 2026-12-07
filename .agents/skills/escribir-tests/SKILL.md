---
name: escribir-tests
description: Escribe tests útiles para minimarket-pos: qué probar, cómo y qué evitar. Úsala al agregar lógica no trivial o al corregir un bug.
---

# Escribir tests

## Qué probar

- Cada **criterio de aceptación** de la tarea: si no tiene test, no está probado.
- **Reglas de dominio**: aislamiento por tenant, cálculo de precios e impuestos en el backend, venta solo con turno abierto.
- **Casos borde**: cantidades cero o negativas, redondeo de totales, descuentos, datos vacíos, fechas límite.
- **Un bug corregido** lleva un test que falla sin el arreglo.

## Cómo

- Tests pequeños, con un nombre que diga qué comportamiento verifican.
- Prefiere probar el comportamiento observable, no detalles internos.
- Go: tests de tabla (`table-driven`) y base SQLite en memoria o temporal. TypeScript: lo que ya use el proyecto.
- Datos de prueba mínimos y explícitos en el propio test.

## Qué evitar

- Tests que repiten la implementación (prueban que el código hace lo que hace, no lo que debe).
- Tests triviales que no pueden fallar.
- **Debilitar o borrar un test para que pase.** Si un test falla, entiende por qué: o el código está mal o el test está mal, y se dice cuál.
- Depender de la hora, del orden de ejecución o de datos compartidos entre tests.

Al terminar, ejecuta los tests y reporta cuáles corriste y su resultado real.
