# Arquitectura

## Diagrama

```mermaid
flowchart LR
    U["Persona<br/>(celular)"] -->|HTTPS| V["Front Next.js<br/>Vercel"]
    U -->|"fetch + CORS"| CF["Cloudflare<br/>(delante de Render)"]
    CF --> API

    subgraph API["API Go · Render (1 instancia, sin estado persistente)"]
        direction TB
        MW["middleware<br/>observe · recoverer · CORS<br/>rate limit por IP · captcha"]
        SIT["situacion.Service<br/>cache LRU · singleflight · stale"]
        BR["bcra.Guarded<br/>circuit breaker"]
        RT["bcra.Retrying<br/>backoff + jitter"]
        CL["bcra.Client<br/>timeout 3 s"]
        PL["planner<br/>puro, sin IO"]
        MW --> SIT --> BR --> RT --> CL
        MW --> PL
    end

    CL -->|"3 GET en paralelo"| BCRA[("API Central de<br/>Deudores · BCRA")]
    P["Prometheus<br/>(con token)"] -.->|"/metrics"| API
```

La API no tiene base de datos. Lo único que dura más que un request es la cache en memoria, indexada por HMAC del CUIT ([ADR 0004](adr/0004-privacidad-hmac.md)).

## Recorrido de `GET /api/v1/situacion/{cuit}`

1. **Front.** Valida el dígito verificador antes de mandar nada. Al abrir la página ya hizo un `GET /healthz` para despertar al servidor si estaba dormido.
2. **Middleware.** En orden:
   - `observe` mide la latencia con la ruta como patrón (`/api/v1/situacion/{cuit}`), así que el CUIT nunca llega a una métrica ni a un log.
   - `recoverer` convierte un panic en un 500, logueando solo el tipo.
   - Headers de seguridad y CORS (solo el dominio de Vercel).
   - Rate limit por IP real (`CF-Connecting-IP`): 10 por minuto, ráfaga de 5. Si se pasa, responde 429.
   - Captcha Turnstile, si está activado.
3. **Handler.** Valida el CUIT de nuevo (dígito verificador) y si no es válido responde 400 con un mensaje claro.
4. **`situacion.Service`:**
   - Si hay cache **fresca** (< 24 h), responde sin tocar el BCRA (`hit`).
   - Si no, `singleflight` agrupa los pedidos simultáneos por el mismo CUIT y sale **una** consulta.
   - La consulta pide deudas, historial de 24 meses y cheques rechazados **en paralelo**, con tope de 10 s en total. Si fallan solo los cheques, se responde igual con `chequesDisponibles: false` y se recachea antes (15 min).
5. **Cliente del BCRA.** Va en capas, de afuera hacia adentro:
   - Breaker: con el circuito abierto responde al instante, sin red.
   - Reintentos: 3 intentos con backoff exponencial y jitter completo, solo en errores transitorios.
   - Cliente: timeout de 3 s por request y validación del JSON. Convierte los montos de miles de $ a centavos ([ADR 0002](adr/0002-dinero-en-centavos.md)).
6. **Si el BCRA falla:**
   - Con un dato retenido (< 72 h), se sirve con `stale: true` y el front avisa (`stale`).
   - Sin dato, responde 503 y el front muestra un mensaje amable.
7. **Front.** Guarda el resultado en `sessionStorage` y navega a `/resultado`. El CUIT nunca va en la URL.

## Recorrido de `POST /api/v1/plan`

1. Rate limit propio, más generoso (60 por minuto), porque es solo CPU.
2. Decodifica con límites: tamaño del body, cantidad de deudas y montos y tasas máximos. Los montos llegan como texto decimal y pasan a centavos sin pasar por float.
3. `planner` simula mes a mes las dos estrategias (avalancha y bola de nieve), siempre cubriendo los mínimos y mandando el excedente a la deuda prioritaria.
4. Si el presupuesto no alcanza para los mínimos, responde 422 con `presupuestoMinimoCentavos`. El front lo usa para ofrecer "probá con $X".
5. Cada plan informa `prioridad`: a qué deuda va lo que sobra. **No** es el orden en que se terminan, porque una deuda barata puede saldarse antes con solo pagar su mínimo.

## Recorrido de `POST /api/v1/oferta`

Comparte el rate limit y las reglas de montos del plan. Recibe la deuda y de 1 a 3 ofertas (anticipo, cuotas, valor de cuota) y devuelve total, diferencia con la deuda, TNA y TEA implícitas ([ADR 0008](adr/0008-de-entender-a-actuar.md)). La usan `/oferta` y el botón «no encuentro la tasa» de `/plan`.

Los mensajes de `/mensaje` se arman en el navegador (`frontend/lib/mensajes.ts`) y no pasan por la API.

## Observabilidad

| Métrica | Para qué |
|---|---|
| `http_request_duration_seconds{route,method,status}` | latencia por endpoint (histograma) |
| `situacion_cache_results_total{result="hit\|miss\|stale"}` | efectividad de la cache y cuántas veces salvó el modo degradado |
| `bcra_errors_total{kind}` | qué tipo de error da el BCRA |
| `bcra_circuit_state` | 0 cerrado, 1 abierto, 2 half-open |
| `ratelimit_rejections_total{route}` | abuso o límites mal calibrados |
| `consultas_total{result}`, `planes_total{result}`, `ofertas_total{result}` | uso real, anónimo (para el README) |

- `/healthz`: el proceso está vivo.
- `/readyz`: listo para tráfico, e informa el estado del circuito. Que el BCRA esté caído **no** lo hace "no listo", porque se sigue sirviendo cache y planes.
- Al apagar, `/readyz` pasa a 503 primero, para que el balanceador deje de mandar tráfico antes de cortar.
- `/metrics` exige `Authorization: Bearer $METRICS_TOKEN` en producción. Sin token configurado, responde 404.

## Dónde está cada cosa

```
backend/
  cmd/api/            main: config, wiring, apagado prolijo
  cmd/fakebcra/       BCRA falso para el load test (latencia y errores configurables)
  internal/bcra/      cliente, DTOs, reintentos, circuit breaker
  internal/situacion/ cache + singleflight + modo degradado
  internal/planner/   tasas, planes y costo real de ofertas (property tests)
  internal/money/     centavos y parseo decimal sin float
  internal/cuit/      validación del dígito verificador (con fuzzing)
  internal/privacy/   HMAC de identificadores
  internal/cache/     interfaz + LRU en memoria
  internal/httpapi/   handlers, middleware, rate limit, Turnstile
  internal/metrics/   Prometheus
  internal/config/    todo por variables de entorno
  testdata/           respuestas reales del BCRA (empresas) y sintéticas (personas)
frontend/             Next.js 16 (App Router), Tailwind, mobile-first
  lib/textos.ts       qué significa cada situación (con fuentes)
  lib/mensajes.ts     mensajes para las entidades (con fuentes legales)
loadtest/             k6 + resultados
docs/adr/             decisiones
```
