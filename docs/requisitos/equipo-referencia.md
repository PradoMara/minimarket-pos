# Equipo de referencia

PC mínimo contra el que se miden los requisitos no funcionales (ver `no-funcionales.md`). Si la app cumple en este equipo, cumple en uno mejor.

| Aspecto | Equipo de referencia | Nota |
|---|---|---|
| CPU | 2 núcleos x86-64, ~2 GHz (tipo Celeron, Pentium o Core i3 de 4ª a 6ª generación) | Sin GPU dedicada |
| RAM | 4 GB | Windows 10 usa ~2 GB en reposo. El presupuesto de memoria de la app se fija en los RNF. |
| Disco | HDD 5400 rpm, 2 GB libres | Peor caso. SSD es recomendado, no mínimo. |
| Pantalla | 1366×768 | [POR CONFIRMAR] si también se soporta 1024×768 |
| Windows | Windows 10, 64 bits | Windows 7 y 8.1 no se soportan [POR CONFIRMAR: WebView2 ya no los soporta] |
| Linux | Ubuntu 22.04 LTS o Debian 12, 64 bits, con WebKitGTK | Versión exacta de WebKitGTK: según la prueba de humo en Linux (T-02) |
| Periféricos | Lector de código de barras USB en modo teclado | Impresora térmica opcional [POR CONFIRMAR] |
| Internet | No requerido | La app es offline-first (ADR-002) |

## Cómo probar

- Ideal: un PC real con estas características.
- Alternativa: una máquina virtual limitada a 2 núcleos y 4 GB de RAM. No reproduce la lentitud de un HDD, así que los tiempos de disco se miden aparte.
