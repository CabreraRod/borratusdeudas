# ADR 0005: Sin login en la v1

**Estado:** aceptada · **Fecha:** 2026-12

## Contexto

La gente con deudas desconfía, con razón, de las webs que piden datos: muchas existen para vender préstamos o bases de datos. Un formulario de registro antes de ver algo útil espanta justo a quien más lo necesita. Además, los datos de la Central de Deudores son públicos: cualquiera los ve en la web del BCRA con el CUIL.

## Decisión

- La v1 no tiene cuentas, ni email, ni cookies de seguimiento, ni publicidad.
- Para consultar alcanza con el CUIL. El plan de pagos se calcula con lo que el usuario carga en el momento y no se guarda.
- La continuidad entre pantallas (resultado → plan) vive en `sessionStorage` del navegador.

## Alternativas descartadas

- **Login para guardar el plan y avisar cambios:** suma valor (es la "alerta temprana" de una fase futura), pero obliga a guardar datos personales, a tener recuperación de cuenta, a dar de baja y a cuidar todo eso.
- **Login con Google:** menos fricción, pero le muestra a Google que la persona está mirando sus deudas.

## Consecuencias

- Un backend sin estado: sin base de datos, sin sesiones, sin datos que filtrar ([ADR 0004](0004-privacidad-hmac.md)).
- El abuso se frena por IP (rate limit) y, si hace falta, con captcha, no con identidad.
- No hay forma de volver a ver un plan otro día sin cargarlo de nuevo. Si los usuarios lo piden, se evalúa en una fase 2, con opt-in explícito.
