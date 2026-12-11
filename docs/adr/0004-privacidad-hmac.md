# ADR 0004: Hashing HMAC del CUIL y cero persistencia de datos personales

**Estado:** aceptada · **Fecha:** 2026-12

## Contexto

El CUIL identifica a una persona y, junto con su situación crediticia, es información sensible. La app no necesita saber quién consultó: solo tiene que responder y, para la cache, reconocer "este CUIT ya lo consulté".

Un SHA-256 pelado del CUIL no protege nada: hay ~10¹⁰ CUILs posibles y se recorren por fuerza bruta en minutos.

## Decisión

- **El CUIL en claro solo vive en memoria durante el request.** No hay base de datos.
- Todo lo que dura más que un request (claves de cache) usa `HMAC-SHA256(secreto, cuit)`. El secreto (`CUIT_HMAC_KEY`, 256 bits) lo genera Render y no sale del servidor. Sin él, el hash no se puede recalcular.
- **Logs sin datos personales:**
  - Los logs (`slog`, JSON) nunca incluyen el path del request; se loguea la ruta con su patrón (`/api/v1/situacion/{cuit}`).
  - Si un handler entra en pánico, se loguea solo el tipo del valor (`%T`), porque el mensaje del panic podría contener el CUIT.
  - Un test (`TestNoCUITInLogsOrMetrics`) hace consultas, provoca un panic y falla si el CUIT aparece en los logs o en `/metrics`, en cualquiera de sus formatos (con o sin guiones).
- **En el front:** el CUIT nunca va en la URL, porque quedaría en el historial, en los logs de Vercel y en los referers. El resultado pasa de una pantalla a otra por `sessionStorage`, que se borra al cerrar la pestaña.
- **Abuso:** rate limit por IP (10 consultas/min, token bucket). La IP sale de `CF-Connecting-IP`, que el cliente no puede falsificar. Hay captcha Turnstile listo para activar por configuración.
- `/metrics` expone solo contadores agregados y exige token en producción.

## Alternativas descartadas

- **Guardar consultas para estadísticas:** el contador anónimo de Prometheus (`consultas_total`) alcanza para el README y no identifica a nadie.
- **Cifrar el CUIL en la cache:** es reversible con la clave y no aporta nada, porque nunca necesitamos recuperar el CUIL.

## Consecuencias

- Si se filtrara la memoria o la cache, quedarían hashes no reversibles sin el secreto.
- Rotar `CUIT_HMAC_KEY` invalida la cache, que es efímera igual. Es inocuo.
- No podemos responder "¿quién consultó mi CUIL?" porque no lo sabemos. Es a propósito.
