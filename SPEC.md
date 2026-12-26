# Mi Situación — MVP (fase 1)

> Web gratuita que le muestra a cualquier argentino su situación en la Central de Deudores del BCRA, en lenguaje simple, y le arma un plan para salir de la mora.
> **Objetivos del proyecto:** (1) ayudar gratis a gente real; (2) pieza de portfolio para un CV de **Senior Backend (Go)**.
> Fases futuras (fuera de alcance acá): negociador con IA, alerta temprana.

---

## Principios (guían toda decisión)
1. **Gratis, sin login y sin publicidad.** Nunca vender datos ni derivar a prestamistas.
2. **Monolito en Go bien hecho.** Sin Kafka, microservicios ni Kubernetes: no hacen falta, y saber eso es parte de lo que se demuestra.
3. **La plata nunca en float.** Todo monto en centavos (`int64`) o en un tipo decimal.
4. **Privacidad como arquitectura.** El CUIL nunca se guarda ni se loguea en texto plano.
5. **Todo servicio externo falla.** El BCRA puede estar lento o caído; la app degrada con elegancia.
6. **Cada decisión importante va en un ADR.**

## Qué tiene que demostrar (para el CV)
- Integración resiliente con un servicio externo que no controlamos.
- Matemática financiera correcta y testeada con property-based tests.
- Privacy by design.
- Observabilidad y performance medida (load test).
- **Usuarios reales**, con métricas de uso en el README.

---

## Alcance v1

### 1. Consulta
- Input: CUIL/CUIT (11 dígitos). Validar el dígito verificador en front y back.
- API pública del BCRA (sin auth, rate limit por IP del lado de ellos):
  - `GET https://api.bcra.gob.ar/centraldedeudores/v1.0/Deudas/{cuit}`
  - `GET https://api.bcra.gob.ar/centraldedeudores/v1.0/Deudas/Historicas/{cuit}`
  - `GET https://api.bcra.gob.ar/centraldedeudores/v1.0/Deudas/ChequesRechazados/{cuit}`
- **Antes de codear:** leer el manual oficial (PDF "Central de Deudores v1.0" del catálogo de APIs del BCRA), hacer requests reales y guardarlas como fixtures JSON. Confirmar los campos, las unidades del monto (verificar si viene en miles de $) y los códigos de error.

### 2. Dashboard "¿Cómo estoy?"
- Una tarjeta por entidad con nombre, monto, días de atraso y situación, traducida así:
  - 1 → "Al día" (verde)
  - 2 → "Atraso leve" (amarillo)
  - 3 → "Con problemas" (naranja)
  - 4 → "Riesgo alto" (rojo)
  - 5 / 6 → "Irrecuperable" (rojo oscuro)
- Indicadores de refinanciación, proceso judicial, etc., explicados en una línea cada uno.
- Gráfico del historial: peor situación por mes.
- Resumen arriba: "Debés $X en N entidades. Tu peor situación es Y."

### 3. Plan "¿Cómo salgo?"
- El usuario completa por cada deuda: saldo real, cuota mínima y TNA o CFT (con un tooltip que explique dónde encontrarlo en el resumen).
- Input: cuánto puede destinar por mes.
- Estrategias:
  - **Avalancha:** primero la de mayor CFT, que es la que menos plata cuesta.
  - **Bola de nieve:** primero la de menor saldo, que da motivación rápida.
- Siempre cubrir los mínimos y mandar el excedente a la deuda prioritaria.
- Output: cronograma mes a mes, fecha estimada de deuda cero, intereses totales en cada estrategia y la diferencia en $.
- Bloque "Qué pasa después de pagar". **Validar estos textos contra fuentes oficiales del BCRA antes de publicar.**

### Fuera de alcance v1
Login, persistencia de datos de usuario, IA, notificaciones, app nativa.

---

## Requisitos de ingeniería (lo "senior")

### Resiliencia del cliente BCRA (`internal/bcra`)
- Timeout por request (p. ej. 3 s) y context propagation.
- Reintentos con backoff exponencial y jitter, solo en errores transitorios (5xx, timeout); nunca en 4xx.
- Circuit breaker: si el BCRA falla de forma sostenida, cortar y responder rápido.
- **Modo degradado:** si hay dato en cache (aunque esté vencido), servirlo con el flag `stale: true` y un aviso en la UI.
- Cache con TTL de 24 h, detrás de una interfaz (`Cache`): en memoria para el MVP y Redis opcional después.
- Coalescing de requests concurrentes por la misma clave (`singleflight`).
- Tests con un fake server que simula latencia, 500, 429 y JSON inválido.

### Dinero y planner (`internal/planner`)
- Tipo `Money` en centavos (`int64`) con redondeo explícito y documentado.
- Conversión de TNA/CFT a tasa mensual en una función aislada y testeada.
- Lógica pura, sin IO, 100 % testeable.
- **Tests de tabla** para los casos borde: presupuesto menor que la suma de mínimos (error claro), tasa 0, deuda ya saldada, una sola deuda, cuota mínima mayor al saldo.
- **Property-based tests** (`testing/quick` o `rapid`):
  - El total pagado nunca es menor al saldo inicial.
  - Ningún saldo queda negativo.
  - Con tasas > 0, avalancha paga ≤ intereses que bola de nieve.
  - El plan siempre termina (no hay bucle infinito si presupuesto > intereses).

### Privacidad
- Cache keys y logs con `HMAC-SHA256(secret, cuit)`; el CUIL en claro solo vive en memoria durante el request.
- Logs estructurados (`slog`) sin PII; un test que falla si aparece un CUIL en el output del logger.
- Rate limit por IP (token bucket) y captcha liviano (Cloudflare Turnstile).
- Texto visible: "Consultá solo tu propio CUIL. Datos públicos del BCRA. No es asesoramiento legal ni financiero."

### Observabilidad
- Métricas Prometheus: latencia por endpoint (histograma), hit/miss/stale de cache, errores y estado del circuit breaker del BCRA, rate-limit rejections.
- `/healthz` (vivo) y `/readyz` (listo).
- Tracing con OpenTelemetry (opcional, si suma).
- Contador anónimo de consultas y planes generados, para el README.

### Calidad y operación
- CI (GitHub Actions): `go vet`, `golangci-lint`, tests con `-race`, cobertura.
- Load test con k6: reportar p50/p95/p99 y RPS sostenido, con cache caliente y fría.
- Dockerfile multi-stage con imagen final distroless.
- Config 100 % por variables de entorno.

---

## Stack
- **Backend:** Go, `net/http` + `chi`, `slog`, Prometheus client.
- **Frontend:** Next.js + Tailwind, mobile-first.
- **Deploy:** front en Vercel, back en Fly.io o Render.

## Estructura
```
/backend
  cmd/api/main.go
  internal/bcra/        # cliente, tipos, mapeo de situaciones, resiliencia
  internal/planner/     # Money, tasas, avalancha / bola de nieve
  internal/cache/       # interfaz + impl. en memoria
  internal/httpapi/     # handlers, middleware (rate limit, logging, métricas)
  internal/privacy/     # hashing de identificadores
  testdata/             # fixtures reales del BCRA
/frontend
  app/                  # landing, /resultado, /plan
/docs
  adr/                  # 0001-monolito.md, 0002-dinero-en-centavos.md, ...
  architecture.md       # diagrama + flujo de un request
/loadtest
  k6.js
```

## ADRs a escribir
1. Monolito en Go en lugar de microservicios.
2. Dinero en centavos `int64` en lugar de float.
3. Cache con modo degradado (stale-while-error) frente al BCRA.
4. Hashing HMAC de CUIL y política de cero persistencia de PII.
5. Sin login en la v1.

## Endpoints
- `GET /api/v1/situacion/{cuit}` → entidades, historial, cheques, `stale`, `fetchedAt`
- `POST /api/v1/plan` → body: deudas y presupuesto; respuesta: cronogramas por estrategia y comparación

## Criterios de "listo"
- [ ] Ingreso un CUIL válido y veo mis entidades explicadas en < 3 s (cache fría) y < 200 ms (cache caliente). *Medido en producción el 26/12/2026, con la red incluida: 3,6 s y 440–590 ms. En el load test local: 0,62 s y 10 ms (p50).*
- [x] CUIL inválido → error claro. BCRA caído con cache → datos con aviso "stale"; sin cache → mensaje amable.
- [x] Cargo 3 deudas y un presupuesto, y veo el cronograma y la comparación entre estrategias.
- [x] Todos los property tests y los tests de tabla del planner en verde; tests con `-race` en CI.
- [x] Ningún CUIL en claro en logs (con test).
- [x] Load test documentado en el README.
- [x] Lighthouse mobile ≥ 90.

## Fase 2: de entender a actuar
Cada deuda lleva a su paso siguiente: evaluar una oferta (`/oferta`) o escribirle a la entidad (`/mensaje`). El porqué y lo que se descartó, en el [ADR 0008](docs/adr/0008-de-entender-a-actuar.md).

## Orden de trabajo
1. Fixtures reales y cliente BCRA con resiliencia y tests contra el fake server.
2. `planner` con TDD y property tests.
3. Endpoints, cache, rate limit, privacidad y métricas.
4. Front mobile: landing → resultado → plan.
5. Deploy, CI, Docker y load test.
6. README: qué es, diagrama, ADRs, métricas de carga y de uso real.
7. Difusión: unos pocos videos explicativos y compartirlo con gente real.

## README final (para el CV)
Una línea de impacto arriba ("Usado por N personas para entender sus deudas"), el problema, una demo en GIF, el diagrama de arquitectura, las decisiones clave con links a los ADRs, los números del load test y cómo correrlo local en un comando.
