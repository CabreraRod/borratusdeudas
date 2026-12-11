# ADR 0006: Hosting gratis: Render para la API y Vercel para el front

**Estado:** aceptada · **Fecha:** 2026-12

## Contexto

La app es gratis para siempre y no tiene ingresos, así que el hosting también tiene que serlo. La API es un contenedor Go sin estado y el front, una app Next.js.

## Decisión

- **API en Render**, plan free, con Blueprint (`render.yaml`):
  - Docker multi-stage con imagen final distroless (sin shell) y usuario sin privilegios.
  - Health check en `/readyz`.
  - Los secretos (`CUIT_HMAC_KEY`, `METRICS_TOKEN`) los genera Render: nunca pasan por el repo ni por la terminal.
  - Deploy automático con cada push a `main`.
- **Front en Vercel**, plan Hobby, con `frontend/` como carpeta raíz y `NEXT_PUBLIC_API_URL` apuntando a la API. CORS solo acepta el dominio de Vercel.
- Queda `backend/fly.toml` como alternativa probada. Fly mantiene la máquina despierta y tiene región en Buenos Aires (`eze`), pero pide tarjeta.

## Alternativas descartadas

- **Fly.io:** mejor latencia desde Argentina y sin "dormir", pero pide tarjeta.
- **VPS propio:** hay que mantener el sistema operativo, el TLS y los parches; no suma a lo que se quiere demostrar.
- **Todo en Vercel (API como funciones):** el cliente del BCRA con breaker, cache en memoria y singleflight necesita un proceso que viva más que un request.

## Consecuencias

- **La API se duerme** tras ~15 min sin tráfico y la primera consulta tarda 15–50 s. El front lo mitiga de dos formas: despierta al servidor con un `GET /healthz` apenas se abre la página (mientras el usuario escribe su CUIL) y, si igual tarda más de 5 s, muestra un aviso que explica la demora.
- Al dormir se pierde la cache en memoria ([ADR 0003](0003-cache-stale-while-error.md)).
- La región de Render es Virginia (EE. UU.), la más cercana disponible en el plan gratis. La latencia extra frente al BCRA es menor que la variación del propio BCRA.
