# Formato de reporte de bug

Úsalo en issues de bug y cuando un agente reporta un problema que encontró.

```
## Resumen
Una frase: qué falla y dónde.

## Pasos para reproducir
1.
2.
3.

## Esperado
Qué debería pasar (cita la regla de negocio o requisito si existe).

## Actual
Qué pasa en realidad. Incluye mensajes de error exactos.

## Entorno
- Sistema operativo y versión:
- Commit o versión de la app:
- Datos usados (sin información sensible):

## Evidencia
Salida de comandos, logs o capturas.

## Causa probable (opcional)
Archivo o módulo sospechoso. Marcar como hipótesis si no está confirmado.

## Severidad
Bloqueante / Alta / Media / Baja, y por qué.
```

Reglas: reportar lo observado, no lo supuesto. Si algo no se pudo reproducir, dilo.
