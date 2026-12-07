# Flujo de trabajo con agentes

Los agentes escriben código; las personas definen, revisan, prueban y aprueban. El cuello de botella es la revisión humana, así que el flujo se diseña para que revisar sea fácil y confiable.

## 1. Definir la tarea (persona)

Crea un issue con la plantilla "Tarea". Lo que importa:

- **Objetivo** claro, en una o dos frases.
- **Criterios de aceptación verificables**: se puede decir "se cumple" o "no se cumple".
- **Alcance**: qué NO se toca. Archivos o módulos permitidos.
- **Cómo probar**.

Una tarea mal definida produce código que parece correcto y no lo es. Si no puedes escribir los criterios, la tarea aún no está lista.

## 2. Trabajar (agente)

- Rama propia desde `main` (`feat/`, `fix/`, `docs/`, `chore/`).
- El agente lee `AGENTS.md`, el issue y los documentos enlazados. Usa la skill `implementar-tarea`.
- Si algo es ambiguo o toca algo de la lista "Cuándo debes parar y preguntar" de `AGENTS.md`, para y pregunta.
- Entrega un PR pequeño con resumen: qué cambió, qué ejecutó de verdad, qué no pudo verificar.

## 3. Revisar y probar (persona)

- Lee el **diff completo**. No basta con ver que los tests pasan.
- Comprueba que cumple los criterios del issue, uno por uno.
- Ejecuta la app o los tests tú mismo. Prueba también un caso borde.
- Busca cambios fuera de alcance, dependencias nuevas, tests debilitados o borrados.
- Si no entiendes algo, pregunta o pide que se simplifique. **No se mergea lo que nadie entiende.**

## 4. Segundo agente como revisor (opcional)

Un agente distinto puede revisar el PR con la skill `revisar-pr` y dejar hallazgos por severidad. Sirve para atrapar errores de más, pero **no reemplaza** la aprobación de una persona.

## 5. Aprobar y mergear

1 aprobación humana, de alguien que no es quien abrió el PR. Squash merge. Se borra la rama.

## Buenas prácticas de supervisión

- **Desconfía de los tests que el propio agente escribió sin que nadie los lea**: pueden probar lo que el código hace y no lo que debería hacer. Revisa que verifiquen los criterios del issue.
- **No aceptes "debería funcionar".** Pide qué se ejecutó y qué salió.
- **Cambios fuera de alcance se rechazan**, aunque sean buenos. Van en otro PR.
- **Corrige la causa, no solo el síntoma.** Si un agente repite un error, ajusta `AGENTS.md` o la skill correspondiente.
- **Contexto corto y concreto rinde más** que un documento largo. Enlaza archivos específicos.
- **Dependencias y esquema de datos son decisiones humanas.**
