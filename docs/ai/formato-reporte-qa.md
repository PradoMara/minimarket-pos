# Formato de reporte de QA

Úsalo para dejar evidencia de qué se probó en una tarea. Va en el PR o en `docs/qa/<tarea>.md` si conviene conservarlo.

```
## Tarea
Enlace al issue o PR.

## Qué se probó
Lista de criterios de aceptación y cómo se comprobó cada uno.

## Entorno
- Sistema operativo y versión:
- Commit:

## Resultados
| Caso | Esperado | Obtenido | OK |
|---|---|---|---|

## Comandos ejecutados
Comandos y su resultado (resumido).

## No verificado
Qué no se pudo probar y por qué.

## Defectos encontrados
Enlaces a issues de bug.
```

Reglas: solo lo realmente ejecutado. "No verificado" siempre se llena, aunque sea para decir "nada".
