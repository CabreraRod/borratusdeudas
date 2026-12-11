# ADR 0007: Métricas de uso con Vercel Web Analytics

**Estado:** aceptada · **Fecha:** 2026-12

## Contexto

El README tiene que decir cuánta gente real usa el sitio ("Usado por N personas"). Hasta ahora el único número eran los contadores de Prometheus `consultas_total` y `planes_total`, que viven en memoria: Render apaga la API tras 15 minutos sin tráfico y cada reinicio los vuelve a cero. Sirven para operar, no para contar uso acumulado.

El conteo no puede romper los principios del proyecto: gratis, sin cookies ni banners, y el CUIL nunca sale del request ([ADR 0004](0004-privacidad-hmac.md)).

## Decisión

- **Vercel Web Analytics** en el front, con `@vercel/analytics` montado en el layout (`components/Medicion.tsx`).
- Cuenta páginas vistas y visitantes únicos sin cookies: Vercel identifica la visita con un hash diario que no guarda la IP.
- **Una visita a `/resultado` es una consulta hecha**: el formulario solo navega ahí después de una respuesta exitosa de la API. Así no hacen falta eventos personalizados.
- Un `beforeSend` recorta cada URL a `origen + camino`, sin `?…` ni `#…`. El CUIT ya no va en la URL (viaja por `sessionStorage`), pero si algún cambio futuro lo pusiera ahí, igual no saldría.

## Alternativas descartadas

- **Contador propio en una base (Postgres gratis):** da números exactos de consultas y planes, pero suma una dependencia y estado a un backend que hoy no tiene ninguno ([ADR 0005](0005-sin-login.md)).
- **Google Analytics:** usa cookies, obliga a un banner de consentimiento y manda datos a un tercero que los usa para publicidad.
- **Persistir los contadores de Prometheus** (Grafana Cloud, por ejemplo): necesita algo que scrapee la API mientras está despierta y no cuenta lo que pasa en el front.

## Consecuencias

- El número del README sale del panel de Analytics del proyecto en Vercel (visitantes únicos y visitas a `/resultado`).
- Los planes de pago no se cuentan por separado: el plan se calcula en la misma página `/plan`. Si hace falta, se puede sumar un evento personalizado más adelante.
- Analytics hay que activarlo una vez en el panel de Vercel (pestaña Analytics del proyecto). Sin eso el script no manda nada.
