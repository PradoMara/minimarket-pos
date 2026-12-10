# Alcance del MVP (v1)

La v1 es una app de escritorio que funciona sin internet, para un minimarket chico: **un tenant, una sucursal y una caja**. Su objetivo es sentar las bases (sobre todo el modelo de datos) para agregar sucursales, cajas y sincronización en la v2. Ver [ADR-004](../adr/ADR-004-modelo-multisucursal-desde-v1.md).

## Entra en la v1

1. **Login local con roles:** administrador y cajero.
2. **Turno de caja:** abrir con fondo inicial y cerrar con cuadre.
3. **Catálogo de productos:** crear, editar y desactivar, con código de barras, precio y categoría.
4. **Buscar o escanear** un producto.
5. **Carrito:** agregar, quitar y cambiar cantidades.
6. **Totales e IVA** calculados en el backend.
7. **Cobro en efectivo** con vuelto.
8. **Pago con tarjeta** solo registrado como medio de pago, sin conectar con el terminal.
9. **Comprobante interno** de venta, no tributario.
10. **Stock por producto:** se descuenta al vender, con ajuste manual y registro de entradas simples.
11. **Alerta de stock bajo** en pantalla.
12. **Anular una venta** con motivo, devolviendo el stock.
13. **Reporte básico** de ventas por turno y por día.
14. **Respaldo** de la base local.

## No entra en la v1

| Funcionalidad | Cuándo |
|---|---|
| Boleta electrónica del SII | Más adelante. Primero simulada, después conectada al SII. [POR CONFIRMAR versión] |
| Sincronización con la nube | v2 |
| Multi-sucursal y varias cajas por sucursal | v2 |
| Más roles además de administrador y cajero | Más adelante [POR CONFIRMAR versión] |
| Productos por peso y balanza | Más adelante [POR CONFIRMAR versión] |
| FEFO, lotes y vencimientos | Más adelante [POR CONFIRMAR versión] |
| Programa de lealtad, cupones y promociones | Más adelante [POR CONFIRMAR versión] |
| Órdenes de compra y costo landed | Más adelante [POR CONFIRMAR versión] |
| Integración con terminal de tarjetas o pasarela de pago | Más adelante [POR CONFIRMAR versión] |
| Dashboards y exportar a PDF o Excel | Más adelante [POR CONFIRMAR versión] |
| Multimoneda e idiomas | Más adelante [POR CONFIRMAR versión] |
| Contacto directo con proveedores | v3 o v4, si se llega |

## Hoja de ruta

- **v1:** offline, un tenant, una sucursal, una caja.
- **v2:** nube, sincronización, varias sucursales y varias cajas por sucursal.
- **v3 y v4 (si se llega):** contacto directo con proveedores.

## Notas

- El comprobante interno **no reemplaza la boleta**. En Chile la boleta es obligatoria, así que el uso comercial real depende de integrarla.
- Ya existe una simulación de la boleta del SII del proyecto anterior (Taller de Integración). Se retomará simulada y luego se conectará al SII real, cuando se aborde el tema legal.
