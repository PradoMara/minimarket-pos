# Requisitos funcionales del MVP (v1)

Solo cubren lo que entra en la v1 (ver [alcance-mvp.md](alcance-mvp.md)). Cada requisito se puede verificar con un sí o un no.

**Supuestos de la v1:** un tenant, una sucursal y una caja (ADR-004); moneda única, peso chileno sin decimales; roles administrador y cajero.

El **cajero** solo vende. Solo ve la compra en curso y puede consultar el stock de un producto. Todo lo demás es del **administrador**.

## Usuarios y acceso

- **RF-01** El sistema exige iniciar sesión con usuario y contraseña. Sin sesión iniciada no se accede a ninguna función.
- **RF-02** Cada usuario tiene un solo rol: administrador o cajero.
- **RF-03** El administrador crea, edita y desactiva usuarios, y define su rol.
- **RF-04** Un usuario desactivado no puede iniciar sesión.
- **RF-05** Al abrir la app por primera vez, sin usuarios creados, el sistema permite crear el administrador inicial. [POR CONFIRMAR cómo se hace]
- **RF-06** El usuario puede cerrar sesión.
- **RF-07** El cajero no puede acceder a las funciones del administrador (catálogo, stock, usuarios, retiros, anulaciones, reportes, respaldo).

## Turno y caja

El sistema no detecta faltantes ni robos: solo informa cuánto efectivo debería haber en la caja. La comparación con el efectivo real la hace el administrador al retirar dinero.

- **RF-08** Sin turno abierto, el sistema no permite iniciar ni cobrar una venta.
- **RF-09** El cajero abre su turno. Solo puede haber un turno abierto a la vez.
- **RF-10** Al abrir el turno, el saldo inicial es el saldo esperado con que terminó la caja en el turno anterior, cargado automáticamente. No se ingresa a mano.
- **RF-11** La primera vez que se usa la caja, el administrador ingresa el saldo inicial. [POR CONFIRMAR]
- **RF-12** El cajero cierra su turno. Al cerrar, el sistema calcula el saldo esperado de la caja (el efectivo que debería haber): saldo inicial + ventas en efectivo − retiros − anulaciones en efectivo.
- **RF-13** El saldo esperado al cerrar queda como saldo inicial del siguiente turno.
- **RF-14** El administrador registra un retiro de efectivo con monto y motivo. El sistema guarda automáticamente la fecha, la hora y el usuario.
- **RF-15** El retiro se puede registrar con el turno abierto o entre turnos, y actualiza el saldo de la caja.
- **RF-16** El sistema no permite un retiro mayor al saldo esperado de la caja. [POR CONFIRMAR: si hay más efectivo real que el esperado, el administrador no podría retirar la diferencia]
- **RF-17** El administrador consulta el historial de movimientos de caja: apertura, ventas en efectivo, retiros, anulaciones y cierre, con fecha, hora y usuario.
- **RF-18** El administrador ve el saldo esperado de la caja en cualquier momento y al registrar un retiro, para compararlo con el efectivo físico. El cajero no ve el saldo.

## Catálogo

- **RF-19** El administrador crea productos con nombre, precio de venta, categoría y código de barras.
- **RF-20** El código de barras es opcional. Si el producto lo tiene, no puede repetirse y el sistema rechaza un código ya usado. Un producto sin código se busca por nombre.
- **RF-21** El administrador crea y renombra categorías.
- **RF-22** El administrador edita los datos de un producto. Cambiar el precio no modifica las ventas ya registradas.
- **RF-23** El administrador desactiva un producto. Un producto desactivado no se puede vender, pero se conserva en el historial de ventas.
- **RF-24** El administrador puede reactivar un producto desactivado.

## Venta

- **RF-25** El cajero busca un producto por nombre o por código de barras.
- **RF-26** Al escanear un código de barras con el lector, el producto se agrega al carrito.
- **RF-27** El cajero cambia la cantidad de un producto del carrito (número entero, mínimo 1) y lo quita del carrito.
- **RF-28** El cajero cancela la compra en curso antes de cobrar. El carrito queda vacío y el stock no cambia.
- **RF-29** Un producto sin stock no se puede agregar al carrito y el sistema muestra el mensaje "Sin stock". [POR CONFIRMAR si además se oculta de la búsqueda]
- **RF-30** No se puede agregar al carrito más cantidad que el stock disponible. El stock nunca queda en negativo.
- **RF-31** Los productos desactivados no aparecen en la búsqueda de venta.
- **RF-32** El backend calcula el total de la venta, el IVA (19%) y el vuelto. La interfaz solo muestra lo que recibe. [POR CONFIRMAR que los precios incluyen IVA]
- **RF-33** Cobro en efectivo: el cajero ingresa el monto recibido y el sistema calcula el vuelto. No acepta un monto menor al total.
- **RF-34** Cobro con tarjeta: el cajero marca la venta como pagada con tarjeta. El sistema no pide ni guarda datos de la tarjeta.
- **RF-35** Una venta se paga con un solo medio de pago. [POR CONFIRMAR]
- **RF-36** Al confirmar el cobro, la venta queda registrada con fecha, hora, cajero, turno, detalle (producto, cantidad y precio unitario), total, IVA y medio de pago.
- **RF-37** Al confirmar el cobro, el stock de cada producto se descuenta en la misma operación. Nunca queda una venta sin descuento de stock ni al revés.
- **RF-38** El sistema genera un comprobante interno con número correlativo, fecha, detalle, total y medio de pago. Indica que no es un documento tributario. [POR CONFIRMAR si se imprime]

## Anulación

- **RF-39** El administrador anula una venta completa. Debe ingresar un motivo.
- **RF-40** Solo se puede anular una venta cuyo turno sigue abierto.
- **RF-41** Al anular, el stock de los productos de la venta se devuelve.
- **RF-42** La venta anulada no se borra. Queda marcada como anulada, con motivo, usuario, fecha y hora, y no cuenta en los reportes de ventas.
- **RF-43** Una venta ya anulada no se puede anular otra vez.
- **RF-44** Al anular una venta en efectivo, su monto sale del saldo de la caja. La devolución del dinero en tarjeta se gestiona fuera del sistema. [POR CONFIRMAR]
- **RF-45** El cajero no puede anular ventas.

## Stock

- **RF-46** Cada producto tiene una cantidad de stock (número entero).
- **RF-47** El administrador registra una entrada de stock con producto y cantidad. El stock aumenta.
- **RF-48** El administrador ajusta el stock de un producto con la nueva cantidad y un motivo.
- **RF-49** Cada cambio de stock (venta, anulación, entrada o ajuste) queda registrado con fecha, hora y usuario.
- **RF-50** El administrador consulta el historial de movimientos de stock de un producto.
- **RF-51** El administrador define un stock mínimo por producto. Cuando el stock es igual o menor al mínimo, el sistema muestra una alerta en pantalla al administrador. [POR CONFIRMAR si el cajero también la ve]
- **RF-52** El cajero consulta el stock de un producto, sin poder modificarlo.

## Reportes

- **RF-53** El administrador consulta el reporte de un turno: cantidad de ventas, total vendido, total por medio de pago, IVA y ventas anuladas.
- **RF-54** El administrador consulta el reporte de un día con los mismos datos, sumando los turnos de ese día.
- **RF-55** El administrador consulta el historial de ventas y el detalle de cada una: productos, cantidades, precios y medio de pago.

## Respaldo

- **RF-56** El administrador genera un respaldo de la base local en un archivo, en la carpeta que elija. [POR CONFIRMAR si también hay respaldo automático]
- **RF-57** El administrador restaura la base desde un archivo de respaldo. [POR CONFIRMAR]
