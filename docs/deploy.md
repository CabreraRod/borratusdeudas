# Deploy

- **Backend:** Render, plan gratis, desde `render.yaml` (Docker).
- **Frontend:** Vercel, plan Hobby (gratis), desde la carpeta `frontend/`.

Los dos se redeployan solos con cada push a `main`.

## 1. Backend en Render

1. Entrá a <https://dashboard.render.com> e iniciá sesión con GitHub.
2. **New → Blueprint** y elegí el repo `CabreraRod/borratusdeudas`. Render lee `render.yaml` y propone el servicio `mi-situacion-api`.
3. Te va a pedir dos valores:
   - `ALLOWED_ORIGINS`: por ahora dejalo vacío. Lo completás en el paso 3.
   - `TURNSTILE_SECRET`: vacío por ahora (sin captcha).
4. **Apply.** El primer build tarda unos minutos. Cuando termine, copiá la URL del servicio, por ejemplo `https://mi-situacion-api.onrender.com`.
5. Probá que responda: `https://mi-situacion-api.onrender.com/healthz` tiene que devolver `{"status":"ok"}`.

`CUIT_HMAC_KEY` la genera Render solo, y nadie la ve. Si alguna vez la cambiás, la cache se invalida, pero no se pierde nada porque no guardamos datos.

`METRICS_TOKEN` también la genera Render. Protege `/metrics`: sin el token responde 401, y si la variable falta, en producción responde 404. Para ver las métricas (por ejemplo, cuántas consultas hubo), copiá el valor desde Render → Environment y:

```sh
curl -H "Authorization: Bearer $METRICS_TOKEN" https://mi-situacion-api.onrender.com/metrics | grep -E "^(consultas|planes)_total"
```

Los contadores viven en memoria: se reinician cuando Render duerme o redeploya el servicio. Para un total histórico hay que juntarlos desde afuera (por ejemplo, Grafana Cloud gratis haciendo scrape con el token).

## 2. Frontend en Vercel

1. Entrá a <https://vercel.com/new> e importá el repo.
2. **Root Directory:** `frontend`. El framework (Next.js) lo detecta solo.
3. **Environment Variables:**
   - `NEXT_PUBLIC_API_URL` = la URL de Render del paso 1, sin barra al final.
4. **Deploy.** Copiá la URL que te da, por ejemplo `https://mi-situacion.vercel.app`.

## 3. Conectar los dos

En Render, abrí el servicio → **Environment** → `ALLOWED_ORIGINS` = la URL de Vercel (si tenés varias, separalas con comas). Guardá: Render redeploya solo.

Sin este paso, el navegador bloquea las consultas (CORS).

## 4. Captcha (opcional, recomendado antes de difundir)

1. En Cloudflare → **Turnstile → Add site**, con el dominio de Vercel. Te da una *site key* (pública) y un *secret*.
2. Vercel: `NEXT_PUBLIC_TURNSTILE_SITE_KEY` = la site key → redeploy.
3. Render: `TURNSTILE_SECRET` = el secret.

## Qué esperar del plan gratis

- Render apaga el backend después de ~15 minutos sin tráfico. La primera consulta después tarda 30–60 s: la página despierta al servidor apenas se abre y, si tarda, avisa.
- Al apagarse se pierde la cache en memoria. Las consultas siguientes vuelven a ir al BCRA.
- Si el proyecto crece, la alternativa está lista en `backend/fly.toml` (Fly.io, Buenos Aires, siempre prendido, unos pocos dólares por mes).
