# ADR-004: Modelo de datos multisucursal desde la v1

- **Estado:** Propuesto
- **Fecha:** 2026-12-10

## Contexto

La v1 atiende a un minimarket chico: un tenant, una sucursal y una caja, sin internet obligatorio. La v2 agregará nube, sincronización, sucursales y varias cajas. Cambiar el esquema de datos después, con datos reales en uso, es caro y riesgoso.

Casos que el modelo debe poder representar sin rehacerse:

- Una sucursal con tres cajas: las tres comparten un solo inventario.
- Una empresa con dos sucursales: cada sucursal tiene su inventario y sus cajas.

## Decisión

1. **En la v1 hay un solo tenant, una sucursal y una caja.** Para el usuario no hay nada que elegir. El asistente de primer inicio pide el nombre del negocio y crea el tenant, la sucursal y la caja.
2. **El modelo de datos ya es multisucursal** (complementa ADR-002):
   - Jerarquía: tenant → sucursal → caja.
   - Todo registro lleva `tenant_id`. Los datos de la sucursal (catálogo, precios, stock, turnos y ventas) llevan además `sucursal_id`. Los usuarios y las categorías pertenecen al tenant.
   - Los turnos y las ventas llevan además `caja_id`.
   - El inventario pertenece a la sucursal, no a la caja.
   - El catálogo y los precios pertenecen a la sucursal (`sucursal_id`).
3. **Los roles son datos, no código fijo.** La v1 solo ofrece administrador y cajero, pero agregar roles después no debe requerir cambiar el esquema.
4. **Sincronización en la v2.** En la v2 la app sincroniza cuando hay conexión. Sin conexión se vende igual contra SQLite local y los datos se suben cuando vuelva. La estrategia concreta (conflictos, orden) va en un ADR futuro.

## Alternativas descartadas

- **Modelo simple de una caja y migrar en la v2:** obliga a migrar datos reales y a tocar casi todas las tablas.
- **Soportar multisucursal completo en la v1 (UI y lógica):** alarga la v1 sin necesidad; solo se prepara el modelo.

## Consecuencias

- La v2 puede activar sucursales y cajas sin migraciones grandes.
- Algunas columnas (`sucursal_id`, `caja_id`) tendrán siempre el mismo valor en la v1.
- Hay que probar que las consultas respeten sucursal y tenant desde el principio.
- Si en la v2 una empresa quiere el mismo catálogo en varias sucursales, habrá que copiarlo o sincronizarlo.

## Pendientes

- Estrategia de sincronización y conflictos: [POR CONFIRMAR] (ver ADR-002).
