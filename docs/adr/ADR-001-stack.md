# ADR-001: Stack tecnológico

- **Estado:** Aceptado (versión de Wails [POR CONFIRMAR])
- **Fecha:** [POR CONFIRMAR]

## Contexto

Necesitamos una app de escritorio de POS para Windows y Linux que corra bien en PCs viejos, funcione sin internet y más adelante sincronice con la nube. La construye un equipo de 8 personas que trabaja con agentes de IA y supervisión humana (ADR-003), así que el código debe ser simple y fácil de revisar.

## Decisión

- **Escritorio:** Wails + React + TypeScript + Tailwind (Vite).
- **Datos locales:** SQLite.
- **Nube (fase 2):** Go (monolito modular) + PostgreSQL.
- Solo dos lenguajes en todo el proyecto: **Go** y **TypeScript**.

## Motivos

- **Ligereza:** Wails usa el WebView del sistema en lugar de empaquetar un navegador; binarios y consumo de memoria menores que Electron.
- **Offline-first:** SQLite local permite vender siempre, con o sin conexión.
- **Un solo lenguaje de backend:** Go sirve tanto en el escritorio (lado Wails) como en la nube, y permite compartir lógica de dominio (precios, impuestos, reglas).
- **Código revisable:** Go y React/TS son lenguajes simples, con mucha documentación y buen soporte de agentes de IA; el equipo puede entender y revisar lo que se escribe.

## Alternativas descartadas

- **Electron:** pesado en RAM y disco para PCs viejos.
- **Tauri:** ligero, pero agrega Rust como tercer lenguaje y no se comparte con el backend en la nube.
- **Microservicios:** demasiada complejidad operativa para el tamaño del equipo y el producto (ver ADR-002).

## Riesgos

- **WebKitGTK en Linux:** Wails depende de WebKitGTK; puede haber diferencias de render o versiones según la distribución.
- **Ecosistema de Wails más chico** que el de Electron: menos ejemplos y librerías.
- **Versión de Wails por confirmar:** v2 (estable) o v3. Se decide tras la prueba de humo (ver `docs/tareas-iniciales.md`).

## Pendientes

- Versión de Wails: [POR CONFIRMAR].
- Driver de SQLite para Go: [POR CONFIRMAR].
