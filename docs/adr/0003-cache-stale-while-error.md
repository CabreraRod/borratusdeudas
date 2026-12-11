# ADR 0003: Cache con modo degradado (stale-while-error) frente al BCRA

**Estado:** aceptada · **Fecha:** 2026-12

## Contexto

La API del BCRA es pública, sin SLA y con rate limit por IP. En las pruebas tardó entre 400 y 700 ms, y a veces más de 3 s. La Central de Deudores se actualiza **una vez por mes**, así que un dato de ayer es igual de correcto que uno de hace un segundo.

## Decisión

Cada consulta pasa por estas capas, de afuera hacia adentro:

```
situacion.Service ── cache (fresca 24 h, retenida 72 h) ── singleflight por CUIT
        └── Guarded (circuit breaker) ── Retrying (backoff + full jitter) ── Client (timeout 3 s)
```

- **Cache fresca (24 h):** se responde sin tocar el BCRA.
- **Singleflight:** si llegan 50 pedidos del mismo CUIT a la vez, sale una sola consulta.
- **Reintentos:** solo en errores transitorios (5xx, 429, timeout, red), hasta 3 intentos con backoff exponencial y jitter completo. Nunca en 4xx.
- **Circuit breaker:** se abre con 5 fallas seguidas y queda abierto 30 s; después pasa una sola llamada de prueba. Va *por fuera* de los reintentos, así que una consulta con sus 3 intentos cuenta como una falla.
- **Modo degradado:** si el BCRA falla y hay un dato viejo retenido (hasta 72 h), se sirve con `stale: true` y la UI avisa "datos de una consulta anterior". Si no hay dato, el error es amable (503).
- La cache está detrás de una interfaz (`cache.Cache`). Hoy es en memoria, con LRU y tope de entradas.

## Alternativas descartadas

- **Sin cache:** cada visita le pega al BCRA. Sería lento para el usuario y arriesgaría que nos bloquee por rate limit.
- **Redis desde el día uno:** una instancia gratis, sin estado compartido que justifique otra pieza.
- **Cache solo para lo fresco, sin modo degradado:** el BCRA caído implicaría que la app se cae, justo cuando la gente más la necesita.

## Consecuencias

- El load test mide p95 de 32 ms con cache caliente contra 699 ms en frío.
- Al reiniciar el proceso se pierde la cache (Render gratis se duerme después de un rato sin tráfico). Es aceptable: el primer usuario paga una consulta fría.
- Las claves de cache son HMAC del CUIT, nunca el CUIT ([ADR 0004](0004-privacidad-hmac.md)).
- Métricas: `situacion_cache_results_total{result="hit|miss|stale"}`, `bcra_errors_total` y `bcra_circuit_state`.
