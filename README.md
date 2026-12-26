# Mi Situación

**Entendé tus deudas en el BCRA y armá un plan para salir de la mora. Gratis, sin registro y sin publicidad.**

👉 **[mi-situacion.vercel.app](https://mi-situacion.vercel.app)**

[![CI](https://github.com/CabreraRod/borratusdeudas/actions/workflows/ci.yml/badge.svg)](https://github.com/CabreraRod/borratusdeudas/actions/workflows/ci.yml)

> **Uso real:** recién publicado (diciembre 2026). Acá va el número de personas y de consultas, medido con Vercel Web Analytics: sin cookies y sin guardar la IP ([ADR 0007](docs/adr/0007-metricas-de-uso.md)).

---

## El problema

En Argentina, cualquier banco o financiera consulta la **Central de Deudores del BCRA** antes de darte un crédito, una tarjeta o hasta un alquiler. Ahí figura cada deuda con una "situación" del 1 al 6. Con una sola en situación 3 o peor ya es difícil que te den crédito.

La consulta oficial existe, pero muestra códigos, montos en miles de pesos y términos técnicos sin explicar qué significan ni qué hacer. Y las webs que "te ayudan" suelen querer venderte un préstamo.

**Mi Situación** hace tres cosas:

1. **¿Cómo estoy?** Pegás tu CUIL y ves cada deuda traducida: "Al día", "Atraso leve", "Irrecuperable"… Cada una dice qué significa, qué implica y qué podés hacer, con el historial de los últimos 24 meses.
2. **¿Cómo salgo?** Cargás saldo, cuota mínima y tasa de cada deuda, y cuánto podés pagar por mes. Te muestra mes a mes cuándo terminás con las dos estrategias clásicas, **avalancha** (la más cara primero) y **bola de nieve** (la más chica primero), y cuánta plata te ahorra cada una.
3. **¿Qué le digo al banco?** Para las deudas que hay que negociar: mensajes listos para pedir cuotas, ofrecer una quita o corregir un dato, y una calculadora que muestra cuánto te cobra de verdad la refinanciación que te ofrecen.

## Demo

<p align="center">
  <img src="docs/demo.gif" width="320" alt="Recorrido por el sitio en un celular: se escribe un CUIL, aparece el semáforo con las deudas de cada situación, las deudas agrupadas por situación y un plan de pagos que termina en enero de 2028.">
</p>

<p align="center"><sub>Datos de una persona inventada, servidos por el BCRA de prueba (<code>cmd/fakebcra</code>). No es nadie real.</sub></p>

## Arquitectura

```mermaid
flowchart LR
    U["Persona (celular)"] --> V["Next.js · Vercel"]
    U -->|"fetch + CORS"| API
    subgraph API["API Go · Render"]
        direction TB
        MW["rate limit · CORS · métricas"] --> SIT["cache + singleflight + stale"]
        SIT --> BR["circuit breaker"] --> RT["reintentos + jitter"] --> CL["cliente (timeout 3 s)"]
        MW --> PL["planner (puro)"]
    end
    CL --> BCRA[("API BCRA")]
```

Un monolito en Go sin base de datos. El detalle del recorrido de cada request está en [docs/architecture.md](docs/architecture.md).

## Decisiones clave

| | Decisión | Por qué |
|---|---|---|
| [0001](docs/adr/0001-monolito.md) | **Monolito en Go**, no microservicios | El cuello de botella es el BCRA, no la CPU. Microservicios sumarían red y complejidad sin resolver nada. |
| [0002](docs/adr/0002-dinero-en-centavos.md) | **Plata en centavos `int64`** y tasas en punto fijo | Sin errores de float que se acumulan mes a mes. Hay un único punto de redondeo. |
| [0003](docs/adr/0003-cache-stale-while-error.md) | **Cache con modo degradado** frente al BCRA | Si el BCRA se cae, se sirve el último dato con un aviso, en lugar de un error. |
| [0004](docs/adr/0004-privacidad-hmac.md) | **HMAC del CUIL y cero persistencia** | El CUIL en claro solo vive en memoria durante el request. Un test falla si aparece en logs o métricas. |
| [0005](docs/adr/0005-sin-login.md) | **Sin login** | Quien tiene deudas desconfía de los formularios. Sin cuentas no hay datos que filtrar. |
| [0006](docs/adr/0006-hosting-gratis.md) | **Render + Vercel gratis** | La app es gratis para siempre. La API se duerme, y el front lo compensa. |
| [0007](docs/adr/0007-metricas-de-uso.md) | **Vercel Web Analytics** para medir uso | Cuenta visitas sin cookies ni IP. Los contadores de Prometheus se reinician cuando la API se duerme. |
| [0008](docs/adr/0008-de-entender-a-actuar.md) | **De entender a actuar**: ofertas y mensajes, sin IA | Quien está en mora necesita negociar antes que planificar. Las plantillas verificadas no inventan derechos. |

## Lo que tiene adentro

- **Integración resiliente con un servicio que no controlamos:**
  - Timeout por request y reintentos solo en errores transitorios, con backoff exponencial y *full jitter*.
  - Circuit breaker de tres estados, `singleflight` por CUIT y cache con *stale-while-error*.
  - Todo probado contra un BCRA falso que simula latencia, 500, 429 y JSON roto.
- **Matemática financiera testeada con property-based testing** ([rapid](https://github.com/flyingmutant/rapid), 20.000 casos por corrida en CI). Verifica que:
  - el total pagado nunca baja del saldo;
  - ningún saldo queda negativo;
  - el plan siempre termina;
  - avalancha nunca paga más intereses que bola de nieve;
  - la tasa implícita de una oferta es exacta y coincide con la del plan.

  Los property tests encontraron un bug real: el error de redondeo **se capitaliza** a tasas altas. Está en el [ADR 0002](docs/adr/0002-dinero-en-centavos.md).
- **Privacy by design:**
  - Claves de cache con HMAC-SHA256.
  - Logs con la ruta como patrón y no el path.
  - El panic logueado sin su mensaje.
  - El CUIT nunca en la URL del front.
  - Rate limit por IP real (`CF-Connecting-IP`, no falsificable).
- **Observabilidad:** métricas Prometheus por endpoint, cache, errores del BCRA, estado del breaker y rate limit; `/healthz` y `/readyz`; apagado prolijo.
- **Calidad (CI en cada push):**
  - Backend: `go vet`, golangci-lint, tests con `-race`, cobertura (87 %), property tests largos y fuzzing del parser de CUIT y de montos.
  - Contenedor: build de la imagen Docker y smoke test.
  - Front: lint, typecheck, tests y **Lighthouse mobile ≥ 90** en performance y accesibilidad.

## Load test

Con [k6](https://k6.io), contra un **BCRA falso** con la latencia medida en el real (400–700 ms). El load test nunca se corre contra el BCRA real. 100 usuarios virtuales, 30 s, en una notebook (i7-1365U), cero errores.

| Escenario | p50 | p95 | p99 | RPS |
|---|---|---|---|---|
| Situación, cache caliente | 10 ms | 32 ms | 48 ms | ~4.000 |
| Situación, cache fría (3 consultas al BCRA en paralelo) | 621 ms | 699 ms | 710 ms | ~160\* |
| Plan de pagos (3 deudas) | 6 ms | 19 ms | 58 ms | ~10.700 |

\* En frío el RPS lo limita la latencia del BCRA (100 usuarios / 0,62 s), no el servidor. Cómo reproducirlo y cómo leer los números: [loadtest/README.md](loadtest/README.md).

## Correrlo local

Necesitás Go 1.27+ y Node 24+. En dos terminales:

```sh
# API en :8080 (le pega al BCRA real; en desarrollo genera sola la clave HMAC)
cd backend && go run ./cmd/api
```

```sh
# Front en :3000
cd frontend && npm install && npm run dev
```

Para no depender del BCRA, levantá el falso con `go run ./cmd/fakebcra` y arrancá la API con `BCRA_BASE_URL=http://localhost:9090/centraldedeudores/v1.0`.

```sh
cd backend && go test ./...            # tests
cd frontend && npm test                # tests del front
```

Toda la configuración va por variables de entorno ([config.go](backend/internal/config/config.go)). El deploy está paso a paso en [docs/deploy.md](docs/deploy.md).

## Aviso

Muestra datos públicos del BCRA. **No es asesoramiento legal ni financiero.** Consultá solo tu propio CUIL.
