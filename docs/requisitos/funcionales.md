# Requisitos funcionales del MVP (v1)

Solo cubren lo que entra en la v1 (ver [alcance-mvp.md](alcance-mvp.md)). Cada requisito se puede verificar con un sí o un no.

**IDs:** `RF-<SECCIÓN>-NN`. Un ID publicado en `main` no se renumera ni se reutiliza: si un requisito se elimina, su ID queda retirado; si se agrega uno, toma el siguiente número libre de su sección.

**Supuestos de la v1:** un tenant, una sucursal y una caja (ADR-004); catálogo y precios por sucursal (ADR-004); moneda única, peso chileno sin decimales; roles administrador y cajero; cantidades enteras (sin productos por peso ni fraccionados).

**Roles.** El **cajero** abre y cierra su turno, vende, consulta el stock de un producto y reimprime comprobantes de su turno abierto. No ve el saldo de la caja ni las ventas de otros turnos. El **administrador** puede hacer todo lo del cajero (por ejemplo, cuando el dueño atiende la caja), también vender dentro de un turno abierto por otro usuario (RF-CAJ-17), y además es el único que gestiona catálogo, stock, usuarios, movimientos de caja, anulaciones, reportes y respaldo.

## Usuarios y acceso (USR)

- **RF-USR-01** El sistema exige iniciar sesión con usuario y contraseña. Sin sesión iniciada no se accede a ninguna función.
- **RF-USR-02** Cada usuario tiene un solo rol: administrador o cajero.
- **RF-USR-03** El administrador crea, edita y desactiva usuarios, y define su rol.
- **RF-USR-04** Un usuario desactivado no puede iniciar sesión.
- **RF-USR-05** Al abrir la app sin usuarios creados, un asistente de primer inicio pide el nombre del negocio, el usuario y la contraseña del administrador y el saldo inicial de la caja. Con esos datos crea el tenant, la sucursal, la caja y el administrador inicial.
- **RF-USR-06** El usuario puede cerrar sesión.
- **RF-USR-07** El cajero no puede acceder a las funciones exclusivas del administrador (catálogo, stock, usuarios, movimientos de caja, anulaciones, reportes, respaldo).
- **RF-USR-08** El sistema no permite desactivar ni cambiar de rol al último administrador activo.
- **RF-USR-09** El asistente de primer inicio muestra una clave de recuperación una sola vez. Con esa clave se puede restablecer la contraseña de un administrador sin iniciar sesión. Cómo se genera y se guarda la clave: [POR CONFIRMAR].
- **RF-USR-10** El administrador puede desbloquear a un usuario bloqueado (RNF-SEG-05). El desbloqueo queda registrado con usuario, fecha y hora.

## Turno y caja (CAJ)

El sistema no detecta faltantes ni robos: solo informa cuánto efectivo debería haber en la caja. La comparación con el efectivo real la hace el administrador.

- **RF-CAJ-01** Sin turno abierto, el sistema no permite iniciar ni cobrar una venta.
- **RF-CAJ-02** El cajero o el administrador abre su turno. Solo puede haber un turno abierto a la vez.
- **RF-CAJ-03** Al abrir el turno, el saldo inicial es el saldo esperado actual de la caja (el del cierre anterior, más los movimientos de caja hechos entre turnos), cargado automáticamente. No se ingresa a mano.
- **RF-CAJ-04** La primera vez que se usa la caja, el saldo inicial lo ingresa el administrador en el asistente de primer inicio (RF-USR-05).
- **RF-CAJ-05** El usuario que abrió el turno lo cierra. En casos excepcionales, el administrador puede cerrar el turno abierto por otro usuario; en ese caso el cierre y el conteo quedan a nombre del administrador. No hay duración máxima de turno.
- **RF-CAJ-06** Al cerrar, el sistema calcula el saldo esperado de la caja (el efectivo que debería haber): saldo inicial + efectivo recibido − vuelto − retiros ± correcciones de retiro − anulaciones en efectivo + ingresos de efectivo ± ajustes de caja. Quien cierra ingresa el efectivo contado sin ver el saldo esperado (cierre a ciegas). El sistema guarda el conteo y la diferencia con el saldo esperado (faltante o sobrante); solo el administrador ve el saldo esperado y la diferencia. El conteo no cambia el saldo esperado: si corresponde, el administrador lo corrige con un ajuste de caja (RF-CAJ-14).
- **RF-CAJ-07** El saldo esperado al cerrar, más los movimientos de caja posteriores, es el saldo inicial del siguiente turno (RF-CAJ-03).
- **RF-CAJ-08** El administrador registra un retiro de efectivo con monto y motivo. El sistema guarda automáticamente la fecha, la hora y el usuario.
- **RF-CAJ-09** Un pago a proveedores con efectivo de la caja se registra como retiro, con el proveedor o el concepto en el motivo.
- **RF-CAJ-10** El retiro se puede registrar con el turno abierto o entre turnos, y actualiza el saldo esperado.
- **RF-CAJ-11** El sistema no permite un retiro mayor al saldo esperado de la caja. No exige un monto mínimo en la caja: el administrador decide cuánto efectivo deja para dar vuelto.
- **RF-CAJ-12** El administrador corrige un retiro mal registrado con un movimiento inverso que hace referencia al retiro original. El retiro original no se edita ni se borra (RNF-SEG-04).
- **RF-CAJ-13** El administrador registra un ingreso de efectivo con monto y motivo (por ejemplo, sencillo para dar vuelto). El sistema guarda la fecha, la hora y el usuario, y el saldo esperado aumenta.
- **RF-CAJ-14** El administrador registra un ajuste de caja: ingresa el efectivo contado, el sistema calcula la diferencia con el saldo esperado (faltante o sobrante) y la guarda con motivo, usuario, fecha y hora. Desde ese momento el saldo esperado es el efectivo contado.
- **RF-CAJ-15** El administrador consulta el historial de movimientos de caja: apertura, ventas en efectivo, retiros, correcciones de retiro, ingresos, ajustes, anulaciones y cierre, con fecha, hora y usuario.
- **RF-CAJ-16** El administrador ve el saldo esperado de la caja en cualquier momento y al registrar un retiro, un ingreso o un ajuste. El cajero no ve el saldo.
- **RF-CAJ-17** Dentro de un turno abierto pueden vender quien lo abrió y cualquier administrador. Otro cajero no puede vender en él. Cada venta queda a nombre del usuario que la cobró, y el reporte del turno suma todas sus ventas.
- **RF-CAJ-18** Si la app se cierra con un turno abierto, al volver a abrirla el turno sigue abierto y solo puede continuar quien lo abrió o un administrador.
- **RF-CAJ-19** La acción de cerrar turno está en un lugar separado de la pantalla de venta (carrito y total a pagar), para que no se cierre el turno por error durante una venta. La ubicación exacta se define en el diseño de la interfaz.
- **RF-CAJ-20** Al cerrar el turno, si hay un carrito sin cobrar, el sistema lo descarta: no se registra una venta ni se descuenta stock.
- **RF-CAJ-21** El efectivo contado se ingresa una sola vez al cerrar y no se puede modificar después. Un error en el conteo lo corrige el administrador con un ajuste de caja (RF-CAJ-14).
- **RF-CAJ-22** El cajero no recibe un resumen del cierre. El cierre queda registrado y el administrador lo consulta en el reporte del turno (RF-REP-01).

## Catálogo (CAT)

- **RF-CAT-01** El administrador crea productos con nombre, precio de venta, categoría y código de barras. El stock inicial de un producto nuevo es 0. El catálogo y los precios pertenecen a la sucursal.
- **RF-CAT-02** El código de barras es opcional. Si el producto lo tiene, no puede repetirse dentro de la sucursal y el sistema rechaza un código ya usado. Un producto sin código se busca por nombre.
- **RF-CAT-03** El administrador crea y renombra categorías.
- **RF-CAT-04** El administrador edita los datos de un producto. Cambiar el precio no modifica las ventas ya registradas.
- **RF-CAT-05** El administrador desactiva un producto. Un producto desactivado no se puede vender, pero se conserva en el historial de ventas.
- **RF-CAT-06** El administrador puede reactivar un producto desactivado.

## Venta (VEN)

- **RF-VEN-01** El cajero busca un producto por nombre o por código de barras.
- **RF-VEN-02** Al escanear un código de barras con el lector, el producto se agrega al carrito.
- **RF-VEN-03** Para lo que no tiene código de barras ni está en el catálogo (por ejemplo, frutas y verduras pesadas en balanza), el cajero agrega al carrito un ítem por monto libre: ingresa solo el monto a cobrar y continúa el flujo de cobro. El monto ingresado incluye IVA. El cajero puede agregar una descripción opcional. Ese ítem no descuenta stock. Tope o confirmación sobre cierto monto: [POR CONFIRMAR].
- **RF-VEN-04** El cajero cambia la cantidad de un producto del carrito (número entero, mínimo 1) y lo quita del carrito.
- **RF-VEN-05** El cajero cancela la compra en curso antes de cobrar. El carrito queda vacío y el stock no cambia.
- **RF-VEN-06** Un producto con stock menor o igual a 0 aparece en la búsqueda con el aviso "Sin stock", pero se puede agregar al carrito y vender igual: si está en la góndola, hay stock.
- **RF-VEN-07** Se puede vender más cantidad que el stock registrado. En ese caso el stock queda en negativo y el administrador lo corrige con un ajuste (RF-STK-03).
- **RF-VEN-08** Los productos desactivados no aparecen en la búsqueda de venta.
- **RF-VEN-09** Los precios de venta incluyen IVA (19%). El backend calcula el total de la venta, desglosa el IVA incluido sobre el total de la venta (no línea por línea) y calcula el vuelto. La regla de redondeo del IVA (redondear o truncar) debe coincidir con la del SII: [POR CONFIRMAR]. La interfaz solo muestra lo que recibe.
- **RF-VEN-10** Cobro en efectivo: el cajero ingresa el monto recibido en efectivo y el sistema calcula el vuelto. El vuelto se calcula solo sobre la parte pagada en efectivo.
- **RF-VEN-11** Cobro con tarjeta: el cajero registra el monto pagado con tarjeta, que no puede superar lo que falta por pagar. El sistema no pide ni guarda datos de la tarjeta.
- **RF-VEN-12** Una venta se puede pagar con más de un medio de pago (efectivo y tarjeta). La suma de los pagos debe cubrir el total y solo el efectivo puede generar vuelto.
- **RF-VEN-13** Al confirmar el cobro, la venta queda registrada con fecha, hora, usuario que la cobró, turno, detalle (producto o ítem por monto libre, cantidad y precio unitario), total, IVA y detalle de pagos (monto pagado con cada medio de pago).
- **RF-VEN-14** Al confirmar el cobro, el stock de cada producto se descuenta en la misma operación. Nunca queda una venta sin descuento de stock ni al revés.
- **RF-VEN-15** El sistema genera un comprobante interno con número correlativo por caja, fecha, detalle, total y medios de pago. Indica que no es un documento tributario. Se imprime en una impresora térmica si hay una conectada. Si no hay impresora o la impresión falla, la venta se cobra igual, el comprobante se muestra en pantalla y se puede reimprimir después. El administrador puede reimprimir cualquier comprobante; el cajero, solo los de ventas de su turno abierto. Cada reimpresión queda registrada con fecha, hora y usuario.
- **RF-VEN-16** El número del comprobante empieza en 1, nunca se reinicia ni se reutiliza y no tiene huecos: se asigna en la misma operación que registra la venta (RNF-CON-01). Es por caja para que, en la v2, dos cajas sin conexión no emitan números repetidos (ADR-002). Una venta anulada conserva su número. Una reimpresión indica "COPIA".

## Anulación (ANU)

- **RF-ANU-01** El administrador anula una venta completa. Debe ingresar un motivo.
- **RF-ANU-02** Solo se puede anular una venta cuyo turno sigue abierto. Es intencional. Consecuencias aceptadas en la v1: un error descubierto después del cierre no se corrige en los reportes, el stock solo se corrige con un ajuste (RF-STK-03) y una devolución posterior en efectivo se registra solo como retiro (RF-CAJ-08). La anulación diferida y la devolución de productos quedan para la v2: [POR CONFIRMAR].
- **RF-ANU-03** Al anular, el stock de los productos de la venta se devuelve.
- **RF-ANU-04** La venta anulada no se borra. Queda marcada como anulada, con motivo, usuario, fecha y hora, y no cuenta en los reportes de ventas.
- **RF-ANU-05** Una venta ya anulada no se puede anular otra vez.
- **RF-ANU-06** Al anular una venta, del saldo esperado de la caja sale el efectivo recibido menos el vuelto entregado (el efectivo que quedó en la caja por esa venta). Si el saldo no alcanza, la anulación se permite y el saldo esperado queda negativo, visible para el administrador. La devolución de lo pagado con tarjeta se gestiona fuera del sistema; el sistema solo registra la anulación.
- **RF-ANU-07** El cajero no puede anular ventas.

## Stock (STK)

- **RF-STK-01** Cada producto tiene una cantidad de stock (número entero).
- **RF-STK-02** El administrador registra una entrada de stock con producto y cantidad mayor que 0. El stock aumenta.
- **RF-STK-03** El administrador ajusta el stock de un producto con la nueva cantidad y un motivo.
- **RF-STK-04** Cada cambio de stock (venta, anulación, entrada o ajuste) queda registrado con fecha, hora y usuario.
- **RF-STK-05** El administrador consulta el historial de movimientos de stock de un producto.
- **RF-STK-06** El stock mínimo por producto es opcional; por defecto un producto no tiene mínimo. Si lo define el administrador y el stock es igual o menor al mínimo, el sistema muestra una alerta en pantalla. Solo el administrador ve la alerta. Dónde se muestra la alerta: [POR CONFIRMAR].
- **RF-STK-07** Un producto con stock negativo genera siempre una alerta para el administrador, tenga o no un stock mínimo definido.
- **RF-STK-08** El cajero consulta el stock de un producto, sin poder modificarlo.

## Reportes (REP)

- **RF-REP-01** El administrador consulta el reporte de un turno: cantidad de ventas, total vendido, total por medio de pago, IVA, ventas anuladas y, si el turno está cerrado, quién lo cerró, el efectivo contado, el saldo esperado y la diferencia.
- **RF-REP-02** El administrador consulta el reporte de un día, de una semana o de un mes con los mismos datos, sumando los turnos del período elegido. Un turno pertenece al día en que se abrió, aunque cierre después de medianoche.
- **RF-REP-03** El administrador consulta el historial de ventas y el detalle de cada una: productos, cantidades, precios y medio de pago.

## Respaldo (RES)

- **RF-RES-01** El administrador genera un respaldo manual de la base local en un archivo, en la carpeta que elija. Además, el sistema genera un respaldo automático una vez al día. Se guarda en una carpeta local del equipo (ubicación y espacio necesario: [POR CONFIRMAR]). Si la app no se abrió ese día, no se genera respaldo ese día; se genera al abrirla. Se conservan los últimos 7 respaldos diarios.
- **RF-RES-02** Se puede generar un respaldo con un turno abierto. El archivo queda consistente: no contiene una venta a medias (RNF-CON-01).
- **RF-RES-03** Si un respaldo automático falla (por ejemplo, por disco lleno), el sistema avisa al administrador.
- **RF-RES-04** El administrador restaura la base desde un archivo de respaldo. Antes de restaurar, el sistema exige que no haya turno abierto, muestra la fecha del respaldo, advierte que se perderán los datos registrados después de esa fecha, pide confirmación y genera un respaldo del estado actual. Si el archivo no es válido, no se restaura nada.
- **RF-RES-05** El archivo de respaldo no se cifra en la v1. Es una limitación conocida; el cifrado queda para la v2.
