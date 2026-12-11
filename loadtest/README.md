# Load test

El load test **nunca** se corre contra la API real del BCRA: es un servicio público que no controlamos y hay que cuidarlo. Para eso está `backend/cmd/fakebcra`, que responde lo mismo que el BCRA con latencia y errores configurables.

## Cómo correrlo

```sh
# 1. BCRA falso: 400 ms + hasta 300 ms de variación (lo que medimos en la API real)
cd backend
go run ./cmd/fakebcra -latency 400ms -jitter 300ms

# 2. La API apuntando al falso, sin rate limit (si no, el test mide el 429)
BCRA_BASE_URL=http://localhost:9090/centraldedeudores/v1.0 \
RATE_SITUACION_PER_MIN=10000000 RATE_SITUACION_BURST=100000 \
RATE_PLAN_PER_MIN=10000000 RATE_PLAN_BURST=100000 \
CACHE_MAX_ENTRIES=200000 LOG_LEVEL=warn \
go run ./cmd/api

# 3. Cada escenario
k6 run -e ESCENARIO=caliente -e VUS=100 loadtest/k6.js
k6 run -e ESCENARIO=fria     -e VUS=100 loadtest/k6.js
k6 run -e ESCENARIO=plan     -e VUS=100 loadtest/k6.js
```

Para probar el modo degradado, agregá `-error-rate 0.3` al BCRA falso.

## Resultados

Medido el 11/12/2026 en una notebook (Intel i7-1365U, 12 hilos, 32 GB), con k6, la API y el BCRA falso en la misma máquina, 100 usuarios virtuales durante 30 s. Cero errores en los tres escenarios.

| Escenario | Qué mide | p50 | p95 | p99 | RPS sostenido |
|---|---|---|---|---|---|
| Situación, cache caliente | lectura de cache + armado del JSON | 10 ms | 32 ms | 48 ms | ~4.000 |
| Situación, cache fría | 3 requests en paralelo al BCRA (falso, 400–700 ms) | 621 ms | 699 ms | 710 ms | ~160 |
| Plan (3 deudas) | simulación pura, sin IO | 6 ms | 19 ms | 58 ms | ~10.700 |

Criterios del SPEC: < 3 s en frío ✓ y < 200 ms en caliente ✓.

Cómo leer los números:

- **Cache fría:** la latencia es la del BCRA más ~10 ms propios. Las tres consultas (deudas, historial y cheques) van en paralelo, así que se paga la más lenta y no la suma. El RPS no mide al servidor: con 100 usuarios esperando ~0,6 s cada uno, el máximo posible es 100 / 0,62 ≈ 160.
- **Cache caliente y plan:** acá sí se ve el servidor, que comparte la CPU con k6. En un servidor dedicado los números serían mejores.
- En producción, el límite real es el rate limit por IP (10 consultas por minuto) y la paciencia del BCRA, no la CPU.
