# Requisitos no funcionales del MVP (v1)

Se miden contra el [equipo de referencia](equipo-referencia.md). Las cifras son una propuesta inicial: se validan midiendo en ese equipo y se ajustan en el PR si hace falta.

**Datos de prueba de referencia** [POR CONFIRMAR]: 5.000 productos y 100.000 ventas registradas (≈ un año de un minimarket).

## Rendimiento

- **RNF-01** Agregar un producto al carrito (desde el escaneo o la selección hasta verlo en el carrito) tarda 1 segundo o menos.
- **RNF-02** Buscar un producto por nombre muestra resultados en 1 segundo o menos.
- **RNF-03** Confirmar un cobro (venta registrada, stock descontado y comprobante generado) tarda 2 segundos o menos.
- **RNF-04** La app abre hasta la pantalla de login en 10 segundos o menos.
- **RNF-05** Los reportes de un turno y de un día se muestran en 3 segundos o menos.

## Offline

- **RNF-06** Todas las funciones de la v1 funcionan sin conexión a internet. La app no la pide ni muestra errores de red en ningún momento.

## Recursos

- **RNF-07** Con una venta en curso, la app usa 300 MB de RAM o menos.
- **RNF-08** Tras 8 horas de uso continuo, la app usa 400 MB de RAM o menos.
- **RNF-09** La app instalada, sin contar la base de datos, ocupa 150 MB o menos. [POR CONFIRMAR]

## Plataformas

- **RNF-10** La app funciona con las mismas funciones en Windows 10 (64 bits) y en Ubuntu 22.04 LTS o Debian 12 (64 bits).
- **RNF-11** Las pantallas de venta se ven completas en 1366×768, sin scroll horizontal ni elementos cortados.

## Confiabilidad e integridad de datos

- **RNF-12** Si se corta la luz o se cierra la app a la fuerza durante un cobro, la venta queda completa (con su stock descontado) o no queda registrada. Nunca a medias.
- **RNF-13** Los montos se guardan y calculan en pesos enteros, sin decimales ni errores de redondeo.
- **RNF-14** Generar un respaldo con los datos de prueba de referencia tarda 30 segundos o menos. [POR CONFIRMAR]
- **RNF-15** Después de restaurar un respaldo, la app abre y muestra los datos del respaldo.

## Seguridad

- **RNF-16** Las contraseñas no se guardan en texto plano.
- **RNF-17** Los permisos por rol se validan en el backend, no solo en la interfaz. Un cajero no puede ejecutar operaciones de administrador aunque modifique la interfaz.
- **RNF-18** La app nunca pide ni guarda datos de tarjeta (número, vencimiento o CVV).
- **RNF-19** Las operaciones críticas (apertura y cierre de turno, retiros, anulaciones, ajustes de stock) registran usuario, fecha y hora, y la app no permite editar ni borrar ese registro.

## Preparación para la v2

- **RNF-20** Todo registro de negocio tiene un ID UUID generado en el equipo y fechas de creación y de modificación (ADR-002).
- **RNF-21** Todo registro de negocio lleva `tenant_id` y `sucursal_id`, y los turnos y ventas llevan además `caja_id` (ADR-004).

## Usabilidad

- **RNF-22** El flujo completo de una venta (agregar productos, cobrar y generar el comprobante) se puede hacer solo con teclado y lector de código de barras, sin mouse.
- **RNF-23** La interfaz y los mensajes de error están en español de Chile.

## Calidad

- **RNF-24** La lógica de negocio crítica (totales, IVA, vuelto, saldo de caja y stock) tiene tests automatizados que pasan antes de abrir cada PR.
