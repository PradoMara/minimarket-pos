# ADR-002: Monolito modular offline-first

- **Estado:** Aceptado
- **Fecha:** [POR CONFIRMAR]

## Contexto

Un minimarket no puede dejar de vender si se cae internet. El equipo es chico, por lo que no puede mantener ni revisar con calma infraestructura distribuida.

## Decisión

1. **Monolito modular:** una sola aplicación por lado (escritorio y nube), dividida en módulos por dominio (por ejemplo ventas, caja, inventario). Los módulos se comunican con llamadas en el mismo proceso, sin colas ni red.
2. **Offline-first:** el escritorio trabaja siempre contra SQLite local. La nube (Go + PostgreSQL, fase 2) se usa para sincronizar y consolidar, no para vender.
3. **Modelo de datos preparado para sincronizar desde el día uno:**
   - **IDs UUID generados en el cliente:** cada registro nace con su ID en el equipo donde se crea, sin depender del servidor. Así dos cajas offline nunca chocan al subir datos.
   - **Fecha de modificación en cada registro** (y de creación): permite saber qué cambió desde la última sincronización.
   - **`tenant_id` en cada registro de negocio:** aislamiento por tenant en local y en la nube.

## Alternativas descartadas

- **Microservicios + Kafka + Kong + Kubernetes:** usado en el proyecto anterior; demasiado costo de operación y aprendizaje para este equipo.
- **Online-only (todo contra la nube):** la venta se detiene sin internet.
- **IDs autoincrementales:** chocan al sincronizar varias cajas offline.

## Consecuencias

- Desarrollo y despliegue simples: un binario de escritorio y, en fase 2, un servicio en la nube.
- Los límites entre módulos dependen de la disciplina del equipo, no de la red.
- La estrategia de sincronización y resolución de conflictos queda para un ADR futuro.

## Pendientes

- Estrategia de sincronización y conflictos: [POR CONFIRMAR].
- Lista definitiva de módulos: [POR CONFIRMAR].
