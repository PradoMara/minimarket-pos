# Requisitos no funcionales del MVP (v1)

Se miden contra el [equipo de referencia](equipo-referencia.md). Las cifras son una propuesta inicial: se validan midiendo en ese equipo y se ajustan en el PR si hace falta.

## Rendimiento

Estas metas se verifican a mano en el equipo de referencia antes de entregar.

- **RNF-01** Agregar un producto al carrito (desde el escaneo o la selección hasta verlo en el carrito) tarda 1 segundo o menos.
- **RNF-02** Confirmar un cobro (venta registrada, stock descontado y comprobante generado) tarda 2 segundos o menos.
- **RNF-03** Con una venta en curso, la app usa 300 MB de RAM o menos.

## Offline

- **RNF-04** Todas las funciones de la v1 funcionan sin conexión a internet. La app no la pide ni muestra errores de red en ningún momento.

## Plataformas

- **RNF-05** La app funciona con las mismas funciones en Windows 10 (64 bits) y en Ubuntu 22.04 LTS o Debian 12 (64 bits). Windows 7 y 8.1 están descartados.
- **RNF-06** La interfaz es responsiva y se adapta al tamaño de la ventana. Se prueba como mínimo en 1366×768, sin scroll horizontal ni elementos cortados.

## Confiabilidad e integridad de datos

- **RNF-07** Si se corta la luz o se cierra la app a la fuerza durante un cobro, la venta queda completa (con su stock descontado) o no queda registrada. Nunca a medias.
- **RNF-08** Los montos se guardan y calculan en pesos enteros, sin decimales ni errores de redondeo.
- **RNF-09** Después de restaurar un respaldo, la app abre y muestra los datos del respaldo.

## Seguridad

- **RNF-10** Las contraseñas se guardan con un hash lento (argon2id), nunca en texto plano (ADR-005).
- **RNF-11** Los permisos por rol se validan en el backend, no solo en la interfaz. Un cajero no puede ejecutar operaciones de administrador aunque modifique la interfaz.
- **RNF-12** La app nunca pide ni guarda datos de tarjeta (número, vencimiento o CVV).
- **RNF-13** Las operaciones críticas (apertura y cierre de turno, retiros, anulaciones, ajustes de stock, reimpresión de comprobantes) registran usuario, fecha y hora, y la app no permite editar ni borrar ese registro.
- **RNF-14** Tras 3 intentos fallidos consecutivos de inicio de sesión, el usuario queda bloqueado durante 15 minutos.
- **RNF-15** Se registran los inicios de sesión y los intentos fallidos, con usuario, fecha y hora.
- **RNF-16** La tabla de usuarios guarda el origen de cada cuenta (en la v1, siempre local), para poder sumar otro proveedor de identidad, como Google, en la v2 (ADR-005).

## Preparación para la v2

- **RNF-17** Todo registro de negocio tiene un ID UUID generado en el equipo y fechas de creación y de modificación (ADR-002).
- **RNF-18** Todo registro lleva `tenant_id`. Los datos de una sucursal (catálogo, precios, stock, turnos y ventas) llevan además `sucursal_id`; los usuarios y las categorías pertenecen al tenant y no lo llevan. Los turnos y ventas llevan además `caja_id` (ADR-004).

## Usabilidad

- **RNF-19** El flujo completo de una venta (agregar productos, cobrar y generar el comprobante) se puede hacer solo con teclado y lector de código de barras, sin mouse.
- **RNF-20** La interfaz y los mensajes de error están en español de Chile.

## Calidad

- **RNF-21** La lógica de negocio crítica (totales, IVA, vuelto, saldo de caja y stock) tiene tests automatizados que pasan antes de abrir cada PR.
