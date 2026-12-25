# Requisitos no funcionales del MVP (v1)

Se miden contra el [equipo de referencia](equipo-referencia.md). Las cifras son una propuesta inicial: se validan midiendo en ese equipo y se ajustan en el PR si hace falta.

**IDs:** `RNF-<SECCIÓN>-NN`. Un ID publicado en `main` no se renumera ni se reutiliza (ver [funcionales.md](funcionales.md)).

## Rendimiento (RDM)

Estas metas se verifican a mano en el equipo de referencia, con el volumen de datos de referencia, antes de entregar.

- **RNF-RDM-01** Agregar un producto al carrito (desde el escaneo o la selección hasta verlo en el carrito) tarda 1 segundo o menos. Falta confirmar midiendo que es aceptable con escaneo continuo: [POR CONFIRMAR].
- **RNF-RDM-02** Confirmar un cobro (venta registrada, stock descontado y comprobante mostrado en pantalla) tarda 2 segundos o menos. La impresión térmica no cuenta en esta meta.
- **RNF-RDM-03** Con una venta en curso, la app usa 300 MB de RAM o menos, sumando todos sus procesos (incluido el WebView de Wails). Cifra por medir.
- **RNF-RDM-04** Buscar un producto por nombre muestra resultados en 1 segundo o menos. Cifra por medir: [POR CONFIRMAR].
- **RNF-RDM-05** Tiempo máximo de arranque de la app: [POR CONFIRMAR].

## Offline (OFF)

- **RNF-OFF-01** Todas las funciones de la v1 funcionan sin conexión a internet. La app no la pide ni muestra errores de red en ningún momento.

## Plataformas (PLT)

- **RNF-PLT-01** La app funciona con las mismas funciones en Windows 10 (64 bits) y en Ubuntu 22.04 LTS o Debian 12 (64 bits). Windows 7 y 8.1 están descartados.
- **RNF-PLT-02** La interfaz es responsiva y se adapta al tamaño de la ventana. Se prueba como mínimo en 1366×768, sin scroll horizontal ni elementos cortados.

## Confiabilidad e integridad de datos (CON)

- **RNF-CON-01** Si se corta la luz o se cierra la app a la fuerza durante un cobro, la venta queda completa (con su stock descontado) o no queda registrada. Nunca a medias.
- **RNF-CON-02** Los montos se guardan y calculan en pesos enteros, sin decimales. El redondeo del IVA sigue la regla de RF-VEN-09.
- **RNF-CON-03** Después de restaurar un respaldo, la app abre y muestra los datos del respaldo.
- **RNF-CON-04** Las fechas se guardan en UTC y se muestran en la hora local del equipo.

## Seguridad (SEG)

- **RNF-SEG-01** Las contraseñas se guardan con un hash lento (argon2id), nunca en texto plano (ADR-005).
- **RNF-SEG-02** Los permisos por rol se validan en el backend, no solo en la interfaz. Un cajero no puede ejecutar operaciones de administrador aunque modifique la interfaz.
- **RNF-SEG-03** La app nunca pide ni guarda datos de tarjeta (número, vencimiento o CVV).
- **RNF-SEG-04** Las operaciones críticas (apertura y cierre de turno, retiros y sus correcciones, ingresos y ajustes de caja, anulaciones, ajustes de stock, reimpresión de comprobantes) registran usuario, fecha y hora, y la app no permite editar ni borrar ese registro.
- **RNF-SEG-05** Tras 3 intentos fallidos consecutivos de inicio de sesión, el usuario queda bloqueado durante 15 minutos.
- **RNF-SEG-06** Se registran los inicios de sesión y los intentos fallidos, con usuario, fecha y hora.
- **RNF-SEG-07** La tabla de usuarios guarda el origen de cada cuenta (en la v1, siempre local), para poder sumar otro proveedor de identidad, como Google, en la v2 (ADR-005).
- **RNF-SEG-08** El sistema rechaza una contraseña vacía o más corta que el largo mínimo. Largo mínimo: [POR CONFIRMAR].

## Preparación para la v2 (V2)

- **RNF-V2-01** Todo registro de negocio tiene un ID UUID generado en el equipo y fechas de creación y de modificación (ADR-002).
- **RNF-V2-02** Todo registro lleva `tenant_id`. Todo registro operativo lleva además `sucursal_id` y todo movimiento de dinero lleva además `caja_id`. Los usuarios y las categorías pertenecen al tenant y no llevan `sucursal_id` (ADR-004).

## Usabilidad (USA)

- **RNF-USA-01** El flujo completo de una venta (agregar productos, cobrar y generar el comprobante) se puede hacer solo con teclado y lector de código de barras, sin mouse.
- **RNF-USA-02** La interfaz y los mensajes de error están en español de Chile.

## Calidad (CAL)

- **RNF-CAL-01** La lógica crítica (totales, IVA, vuelto, saldo de caja y stock) tiene tests automatizados.
