"use client";

import { useEffect, useState } from "react";
import { API_URL } from "@/lib/api";
import { IconoReloj } from "./Iconos";

/**
 * El backend corre en un plan gratis que se apaga cuando nadie lo usa, y
 * prenderlo tarda hasta un minuto. Montalo mientras se espera una respuesta:
 * si pasan 5 segundos, explica por qué tarda en vez de dejar a la persona
 * pensando que se colgó.
 */
export function AvisoDemora() {
  const [lento, setLento] = useState(false);
  useEffect(() => {
    const t = setTimeout(() => setLento(true), 5000);
    return () => clearTimeout(t);
  }, []);
  if (!lento) return null;
  return (
    <p role="status" className="mt-3 flex gap-3 rounded-2xl border border-aviso-borde bg-aviso p-4 text-[0.95rem] text-grafito">
      <IconoReloj className="mt-0.5 size-5 shrink-0 text-sit-leve-tinta" />
      <span>
        Está tardando más de lo normal: puede que nuestro servidor se esté despertando o que el BCRA esté lento. Puede
        demorar hasta un minuto, no cierres la página.
      </span>
    </p>
  );
}

/**
 * Despierta el backend apenas se abre la página, así arranca mientras la
 * persona escribe. No manda ningún dato.
 */
export function useDespertarServidor() {
  useEffect(() => {
    fetch(`${API_URL}/healthz`, { cache: "no-store" }).catch(() => {});
  }, []);
}
