# ADR 0001: Monolito en Go en lugar de microservicios

**Estado:** aceptada · **Fecha:** 2026-12

## Contexto

La app hace dos cosas: consultar la Central de Deudores del BCRA y calcular un plan de pagos. La usa gente de a una, sin cuenta, y el cuello de botella es la API del BCRA (400–700 ms por consulta), no nuestra CPU. Corre gratis en una sola instancia de Render.

## Decisión

Un solo binario de Go (`backend/cmd/api`), con los dominios separados en paquetes de `internal/` que no se importan entre sí sin necesidad:

- `bcra`: cliente, reintentos y circuit breaker.
- `situacion`: cache y modo degradado.
- `planner`: lógica pura, sin IO.
- `httpapi`: transporte.

Las dependencias entran por interfaces chicas (`bcra.Fetcher`, `cache.Cache`, `httpapi.SituacionGetter`), así que cada paquete se testea solo.

## Alternativas descartadas

- **Microservicios** (por ejemplo consulta, planner y gateway). Sumarían red, serialización, despliegues coordinados y observabilidad distribuida para resolver un problema de escala que no existe: el load test muestra ~4.000 RPS con cache caliente en una notebook, y el límite real es el rate limit por IP.
- **Colas y workers (Kafka/NATS).** No hay trabajo asíncrono. La consulta es request/response y el usuario espera la respuesta.

## Consecuencias

- Un deploy, un log, un `/metrics`. Se depura con un debugger y no con trazas distribuidas.
- La cache vive en memoria del proceso: si escalamos a más de una instancia, cada una tiene la suya. Está detrás de la interfaz `cache.Cache` para poder cambiarla por Redis sin tocar el resto ([ADR 0003](0003-cache-stale-while-error.md)).
- Si el planner algún día necesitara escalar aparte (no hay indicios), ya es un paquete puro y se puede extraer.
