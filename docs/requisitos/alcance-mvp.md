# Alcance del MVP (v1)

La v1 es una app de escritorio que funciona sin internet, para un minimarket chico (el caso base; el público objetivo sigue siendo el de [AGENTS.md](../../AGENTS.md)): **un tenant, una sucursal y una caja**. Su objetivo es sentar las bases (sobre todo el modelo de datos) para agregar sucursales, cajas y sincronización en la v2. Ver [ADR-004](../adr/ADR-004-modelo-multisucursal-desde-v1.md).

## Entra en la v1

1. **Login local con roles:** administrador y cajero; el administrador gestiona los usuarios. Incluye un asistente de primer inicio.
2. **Turno de caja:** abrir y cerrar. El saldo de la caja pasa solo de un turno al siguiente, sin ingresarlo a mano.
3. **Retiros de efectivo:** el administrador registra cada retiro de la caja, con monto y motivo.
4. **Catálogo de productos:** crear, editar y desactivar, con código de barras, precio y categoría.
5. **Buscar o escanear** un producto.
6. **Carrito:** agregar, quitar y cambiar cantidades. Lo que no tiene código ni está en el catálogo se cobra por monto libre.
7. **Totales e IVA** calculados en el backend.
8. **Cobro en efectivo, con tarjeta o con ambos** en la misma venta. El vuelto solo sale del efectivo.
9. **Pago con tarjeta** solo registrado como medio de pago, sin conectar con el terminal.
10. **Comprobante interno** de venta, no tributario. Se imprime si hay impresora térmica.
11. **Stock por producto:** se descuenta al vender, con ajuste manual y registro de entradas simples. Se puede vender sin stock registrado; el stock queda en negativo hasta que el administrador lo ajuste.
12. **Alerta de stock bajo** en pantalla.
13. **Anular una venta** con motivo, devolviendo el stock.
14. **Reporte básico** de ventas por turno y por día.
15. **Respaldo** de la base local: manual y automático diario, con restauración.

## No entra en la v1

| Funcionalidad | Cuándo |
|---|---|
| Boleta electrónica del SII | v2. Primero simulada, después conectada al SII. Requiere resolver el tema legal. |
| Sincronización con la nube | v2 |
| Multi-sucursal y varias cajas por sucursal | v2 |
| Login con Google | v2, manteniendo el login local como respaldo (ver [ADR-005](../adr/ADR-005-autenticacion-local-v1.md)) |
| Más roles además de administrador y cajero | v2 |
| Productos por peso y balanza (etiquetas automáticas) | v2 |
| FEFO, lotes y vencimientos | v2 |
| Programa de lealtad, cupones y promociones | v2 |
| Órdenes de compra y costo landed | v2 |
| Integración con terminal de tarjetas o pasarela de pago | v2 |
| Dashboards y exportar a PDF o Excel | v2 |
| Multimoneda e idiomas | v2 |
| Contacto directo con proveedores | v3 o v4, si se llega |

## Hoja de ruta

- **v1:** offline, un tenant, una sucursal, una caja.
- **v2:** nube, sincronización, varias sucursales y varias cajas por sucursal, más las funcionalidades marcadas como v2 en la tabla anterior (entre ellas, login con Google y boleta electrónica del SII).
- **v3 y v4 (si se llega):** contacto directo con proveedores.

## Notas

- El comprobante interno, aunque se imprima, **no reemplaza la boleta** y debe decir que no es un documento tributario. En Chile la boleta es obligatoria, así que el uso comercial real depende de integrarla.
- Ya existe una simulación de la boleta del SII del proyecto anterior (Taller de Integración). En la v2 se retomará simulada y luego se conectará al SII real, cuando se resuelva el tema legal.
- Una venta cuyo error se descubre después de cerrar el turno no se puede anular en la v1 (RF-41); es intencional y se revisará en la v2.
- En la v1 no hay nube: el respaldo diario es la protección de los datos hasta la v2.
