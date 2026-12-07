# ADR-003: Desarrollo asistido por agentes con supervisión humana

- **Estado:** Aceptado
- **Fecha:** [POR CONFIRMAR]

## Contexto

El equipo desarrolla con agentes de IA. Escribir código ya no es el cuello de botella: lo es entender, revisar y confiar en lo que se escribe. Sin reglas, un agente puede cambiar cosas fuera de alcance, agregar dependencias, debilitar tests o dar por hecho lo que no ejecutó.

## Decisión

1. **Los agentes escriben; las personas definen, revisan, prueban y aprueban.**
2. **Las reglas para agentes se definen antes de escribir código de la app** (`AGENTS.md`, skills en `.agents/skills/`, formatos en `docs/ai/`) y se ajustan con el uso.
3. **Las tareas se definen por resultado**, con criterios de aceptación verificables y alcance acotado. No por horas.
4. **PR pequeños y enfocados**, para que una persona pueda revisarlos bien.
5. **Aprobación siempre humana**, de alguien distinto a quien abre el PR. Un segundo agente puede revisar, pero no reemplaza a la persona.
6. **Quien abre el PR responde por cada línea** y debe poder explicarla. No se mergea código que nadie entiende.
7. **Los agentes paran y preguntan** ante cambios de arquitectura, esquema de datos, dependencias, reglas de negocio, borrados masivos o configuración del repo.
8. **Se reporta solo lo ejecutado de verdad**, indicando lo no verificado.

## Alternativas descartadas

- **Sin reglas formales para agentes:** inconsistente entre personas y difícil de corregir.
- **Aprobación automática por agente:** nadie queda responsable de entender el código.
- **Tareas medidas en horas:** con agentes la duración de escribir no refleja el costo de revisar.

## Consecuencias

- Hay que escribir bien los issues; es la parte donde más se invierte.
- La revisión humana es obligatoria y consume tiempo del equipo; es el control de calidad.
- Las reglas y skills se mantienen vivas: cuando un agente repite un error, se corrige la regla.

## Pendientes

- Herramientas y modelos permitidos: [POR CONFIRMAR].
- Plazo de revisión de PR: [A ACORDAR POR EL EQUIPO].
