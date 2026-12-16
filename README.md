# minimarket-pos

Punto de venta (POS) y gestión de inventario para comercios chilenos de venta y almacén: minimarkets, almacenes, ferreterías y supermercados.

- **Para quién:** pequeños comercios de Chile, con PCs viejos o nuevos (Windows y Linux). Pensado para escalar a otros países más adelante.
- **Estado:** inicio del proyecto. Todavía no hay código de la app; ver [docs/tareas-iniciales.md](docs/tareas-iniciales.md).
- **Licencia:** [POR DECIDIR].

## Stack

| Parte | Tecnología |
|---|---|
| Escritorio | Wails ([versión POR CONFIRMAR: v2 o v3]) + React + TypeScript + Tailwind (Vite) |
| Datos locales | SQLite (la venta funciona siempre offline) |
| Nube (fase 2) | Go (monolito modular) + PostgreSQL |

Decisiones y motivos: [docs/adr/](docs/adr/).

## Cómo trabajamos

Desarrollamos con agentes de IA y supervisión humana: los agentes escriben, las personas definen, revisan, prueban y aprueban. Reglas en [AGENTS.md](AGENTS.md) y [docs/ai/](docs/ai/).

## Cómo contribuir

Lee [CONTRIBUTING.md](CONTRIBUTING.md). Resumen: rama corta desde `main`, PR con 1 aprobación, squash merge, commits convencionales.
