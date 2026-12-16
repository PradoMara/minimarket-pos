# Requisitos funcionales del MVP (v1)

Solo cubren lo que entra en la v1 (ver [alcance-mvp.md](alcance-mvp.md)). Cada requisito se puede verificar con un sí o un no.

**Supuestos de la v1:** un tenant, una sucursal y una caja (ADR-004); catálogo y precios por sucursal (ADR-004); moneda única, peso chileno sin decimales; roles administrador y cajero.

El **cajero** solo vende. El **administrador** también puede abrir y cerrar turno y vender (por ejemplo, cuando el dueño atiende la caja). Solo ve la compra en curso y puede consultar el stock de un producto. Todo lo demás es del **administrador**.

## Usuarios y acceso

- **RF-01** El sistema exige iniciar sesión con usuario y contraseña. Sin sesión iniciada no se accede a ninguna función.
- **RF-02** Cada usuario tiene un solo rol: administrador o cajero.
- **RF-03** El administrador crea, edita y desactiva usuarios, y define su rol.
- **RF-04** Un usuario desactivado no puede iniciar sesión.
- **RF-05** Al abrir la app sin usuarios creados, un asistente de primer inicio pide el nombre del negocio, el usuario y la contraseña del administrador y el saldo inicial de la caja. Con esos datos crea el tenant, la sucursal, la caja y el administrador inicial.
- **RF-06** El usuario puede cerrar sesión.
- **RF-07** El cajero no puede acceder a las funciones del administrador (catálogo, stock, usuarios, retiros, anulaciones, reportes, ajustes, respaldo).

## Turno y caja

El sistema no detecta faltantes ni robos: solo informa cuánto efectivo debería haber en la caja. La comparación con el efectivo real la hace el administrador al retirar dinero.

- **RF-08** Sin turno abierto, el sistema no permite iniciar ni cobrar una venta.
- **RF-09** El cajero o el administrador abre su turno. Solo puede haber un turno abierto a la vez.
- **RF-10** Al abrir el turno, el saldo inicial es el saldo esperado actual de la caja (el del cierre anterior, descontando los retiros hechos entre turnos), cargado automáticamente. No se ingresa a mano.
- **RF-11** La primera vez que se usa la caja, el saldo inicial lo ingresa el administrador en el asistente de primer inicio (RF-05).
- **RF-12** El usuario que abrió el turno lo cierra. Al cerrar, el sistema calcula el saldo esperado de la caja (el efectivo que debería haber): saldo inicial + efectivo recibido − vuelto − retiros − anulaciones en efectivo.
- **RF-13** El saldo esperado al cerrar, menos los retiros posteriores, es el saldo inicial del siguiente turno (RF-10).
- **RF-14** El administrador registra un retiro de efectivo con monto y motivo. El sistema guarda automáticamente la fecha, la hora y el usuario.
- **RF-15** El retiro se puede registrar con el turno abierto o entre turnos, y actualiza el saldo de la caja.
- **RF-16** El sistema no permite un retiro mayor al saldo esperado de la caja. No exige un monto mínimo en la caja: el administrador decide cuánto efectivo deja para dar vuelto.
- **RF-17** El administrador consulta el historial de movimientos de caja: apertura, ventas en efectivo, retiros, anulaciones y cierre, con fecha, hora y usuario.
- **RF-18** El administrador ve el saldo esperado de la caja en cualquier momento y al registrar un retiro, para compararlo con el efectivo físico. El cajero no ve el saldo.

## Catálogo

- **RF-19** El administrador crea productos con nombre, precio de venta, categoría y código de barras. El catálogo y los precios pertenecen a la sucursal.
- **RF-20** El código de barras es opcional. Si el producto lo tiene, no puede repetirse dentro de la sucursal y el sistema rechaza un código ya usado. Un producto sin código se busca por nombre.
- **RF-21** El administrador crea y renombra categorías.
- **RF-22** El administrador edita los datos de un producto. Cambiar el precio no modifica las ventas ya registradas.
- **RF-23** El administrador desactiva un producto. Un producto desactivado no se puede vender, pero se conserva en el historial de ventas.
- **RF-24** El administrador puede reactivar un producto desactivado.

## Venta

- **RF-25** El cajero busca un producto por nombre o por código de barras.
- **RF-26** Al escanear un código de barras con el lector, el producto se agrega al carrito.
- **RF-27** Para lo que no tiene código de barras ni está en el catálogo (por ejemplo, frutas y verduras pesadas en balanza), el cajero agrega al carrito un ítem por monto libre: ingresa solo el monto a cobrar y continúa el flujo de cobro. Ese ítem no descuenta stock.
- **RF-28** El cajero cambia la cantidad de un producto del carrito (número entero, mínimo 1) y lo quita del carrito.
- **RF-29** El cajero cancela la compra en curso antes de cobrar. El carrito queda vacío y el stock no cambia.
- **RF-30** Un producto sin stock aparece en la búsqueda con el aviso "Sin stock", pero se puede agregar al carrito y vender igual: si está en la góndola, hay stock.
- **RF-31** Se puede vender más cantidad que el stock registrado. En ese caso el stock queda en negativo y el administrador lo corrige con un ajuste (RF-49).
- **RF-32** Los productos desactivados no aparecen en la búsqueda de venta.
- **RF-33** Los precios de venta incluyen IVA (19%). El backend calcula el total de la venta, desglosa el IVA incluido en el total y calcula el vuelto. La interfaz solo muestra lo que recibe.
- **RF-34** Cobro en efectivo: el cajero ingresa el monto recibido en efectivo y el sistema calcula el vuelto. El vuelto se calcula solo sobre la parte pagada en efectivo.
- **RF-35** Cobro con tarjeta: el cajero registra el monto pagado con tarjeta, que no puede superar lo que falta por pagar. El sistema no pide ni guarda datos de la tarjeta.
- **RF-36** Una venta se puede pagar con más de un medio de pago (efectivo y tarjeta). La suma de los pagos debe cubrir el total y solo el efectivo puede generar vuelto.
- **RF-37** Al confirmar el cobro, la venta queda registrada con fecha, hora, cajero, turno, detalle (producto o ítem por monto libre, cantidad y precio unitario), total, IVA y detalle de pagos (monto pagado con cada medio de pago).
- **RF-38** Al confirmar el cobro, el stock de cada producto se descuenta en la misma operación. Nunca queda una venta sin descuento de stock ni al revés.
- **RF-39** El sistema genera un comprobante interno con número correlativo, fecha, detalle, total y medios de pago. Indica que no es un documento tributario. Se imprime en una impresora térmica si hay una conectada. Si no hay impresora o la impresión falla, la venta se cobra igual, el comprobante se muestra en pantalla y se puede reimprimir después. El administrador puede reimprimir cualquier comprobante; el cajero, solo los de ventas de su turno abierto. Cada reimpresión queda registrada con fecha, hora y usuario.

## Anulación

- **RF-40** El administrador anula una venta completa. Debe ingresar un motivo.
- **RF-41** Solo se puede anular una venta cuyo turno sigue abierto. Es intencional: un error descubierto después del cierre no se corrige en la v1.
- **RF-42** Al anular, el stock de los productos de la venta se devuelve.
- **RF-43** La venta anulada no se borra. Queda marcada como anulada, con motivo, usuario, fecha y hora, y no cuenta en los reportes de ventas.
- **RF-44** Una venta ya anulada no se puede anular otra vez.
- **RF-45** Al anular una venta, el monto pagado en efectivo sale del saldo esperado de la caja. La devolución de lo pagado con tarjeta se gestiona fuera del sistema; el sistema solo registra la anulación.
- **RF-46** El cajero no puede anular ventas.

## Stock

- **RF-47** Cada producto tiene una cantidad de stock (número entero).
- **RF-48** El administrador registra una entrada de stock con producto y cantidad. El stock aumenta.
- **RF-49** El administrador ajusta el stock de un producto con la nueva cantidad y un motivo.
- **RF-50** Cada cambio de stock (venta, anulación, entrada o ajuste) queda registrado con fecha, hora y usuario.
- **RF-51** El administrador consulta el historial de movimientos de stock de un producto.
- **RF-52** El administrador define un stock mínimo por producto. Cuando el stock es igual o menor al mínimo, el sistema muestra una alerta en pantalla. Solo el administrador ve la alerta.
- **RF-53** El cajero consulta el stock de un producto, sin poder modificarlo.

## Reportes

- **RF-54** El administrador consulta el reporte de un turno: cantidad de ventas, total vendido, total por medio de pago, IVA y ventas anuladas.
- **RF-55** El administrador consulta el reporte de un día con los mismos datos, sumando los turnos de ese día.
- **RF-56** El administrador consulta el historial de ventas y el detalle de cada una: productos, cantidades, precios y medio de pago.

## Respaldo

- **RF-57** El administrador genera un respaldo manual de la base local en un archivo, en la carpeta que elija. Además, el sistema genera un respaldo automático una vez al día. Se guarda en una carpeta local del equipo. Si la app no se abrió ese día, no se genera respaldo ese día; se genera al abrirla. Se conservan los últimos 7 respaldos diarios.
- **RF-58** El administrador restaura la base desde un archivo de respaldo. Antes de reemplazar los datos actuales, el sistema pide confirmación.
