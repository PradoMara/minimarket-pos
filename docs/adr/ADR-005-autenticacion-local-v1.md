# ADR-005: Autenticación local en la v1

- **Estado:** Propuesto
- **Fecha:** 2026-12-16

## Contexto

Un integrante planteó usar Google o AWS para el inicio de sesión en vez de un login local. La v1 es offline-first (ADR-002): el minimarket puede quedarse sin internet y no todos tienen cuenta de Google. Sin login, no se puede vender.

## Decisión

1. **Login local en la v1**, con usuario y contraseña guardados en SQLite:
   - Contraseñas con hash lento (argon2id), nunca en texto plano.
   - Bloqueo del usuario durante 15 minutos tras 3 intentos fallidos consecutivos.
   - Permisos por rol validados en el backend.
   - Registro de inicios de sesión e intentos fallidos.
2. **Recuperación del administrador:** sin nube ni correo, el asistente de primer inicio muestra una clave de recuperación una sola vez. Con ella se restablece la contraseña de un administrador. No se puede desactivar al último administrador activo.
3. **Login con Google en la v2**, manteniendo el login local como respaldo. La tabla de usuarios guarda desde la v1 el origen de la cuenta (local) para poder sumar ese proveedor.

## Alternativas descartadas

- **Solo Google o AWS Cognito:** exige internet para iniciar sesión y, por lo tanto, para vender.
- **Login local y Google desde la v1:** más trabajo sin tener nube todavía.

## Consecuencias

- Se puede iniciar sesión y vender sin internet.
- La seguridad del login (hash, bloqueo, registro de accesos) la implementamos nosotros y hay que probarla.
- Sumar Google en la v2 no obliga a rediseñar la tabla de usuarios, pero sí a agregar el vínculo con la cuenta externa.

## Pendientes

- Cómo se genera y se guarda la clave de recuperación: [POR CONFIRMAR].
