"use client";

import { Analytics, type BeforeSendEvent } from "@vercel/analytics/next";

/**
 * Cuenta visitas con Vercel Web Analytics: sin cookies y sin guardar la IP.
 * Sirve para la línea "Usado por N personas" del README; una visita a
 * /resultado es una consulta hecha.
 *
 * El CUIT nunca va en la URL, pero igual mandamos solo el camino de la página
 * (sin "?…" ni "#…"): si algún día se cuela un dato en la URL, no sale de acá.
 */
function soloElCamino(e: BeforeSendEvent): BeforeSendEvent {
  const u = new URL(e.url);
  return { ...e, url: `${u.origin}${u.pathname}` };
}

export function Medicion() {
  return <Analytics beforeSend={soloElCamino} />;
}
