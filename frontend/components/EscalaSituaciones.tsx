"use client";

import { useId, useState } from "react";
import type { Severidad } from "@/lib/api";
import { ESCALA, SITUACIONES } from "@/lib/textos";
import { COLOR } from "./Situacion";

/**
 * La escala del BCRA como semáforo que se puede tocar: cada tramo es un botón
 * y abajo se explica el elegido. Si se pasa `actual`, arranca marcado ese.
 * Es un grupo de botones con aria-pressed (no tabs): cambiar de tramo no
 * cambia de "página", solo el texto de abajo.
 */
export function EscalaSituaciones({ actual }: { actual?: Severidad }) {
  const [elegida, setElegida] = useState<Severidad>(actual ?? "ok");
  const id = useId();
  const s = SITUACIONES[elegida];
  const c = COLOR[elegida];
  const numero = ESCALA.indexOf(elegida) + 1;

  return (
    <div className="mt-6">
      <div role="group" aria-label="Situaciones del 1 al 5" className="grid grid-cols-5 gap-1.5">
        {ESCALA.map((sev, i) => {
          const activa = sev === elegida;
          return (
            <button
              key={sev}
              type="button"
              aria-pressed={activa}
              aria-controls={`${id}-detalle`}
              onClick={() => setElegida(sev)}
              className="presionable group flex min-h-11 flex-col items-stretch gap-2 rounded-lg pt-1 text-left"
            >
              <span
                aria-hidden
                className={`h-3 transition-[height] duration-200 ${i === 0 ? "rounded-l-full" : ""} ${i === 4 ? "rounded-r-full" : ""} ${
                  COLOR[sev].pleno
                } ${activa ? "h-5" : "opacity-55 group-hover:opacity-90"}`}
              />
              <span className={`text-sm leading-tight ${activa ? `font-semibold ${COLOR[sev].tinta}` : "text-grafito-suave"}`}>
                <span className="cifras">{i + 1}</span>
                <span className="sr-only">: </span>
                <span className="sr-only sm:not-sr-only sm:block">{SITUACIONES[sev].nombre}</span>
              </span>
            </button>
          );
        })}
      </div>

      <div
        id={`${id}-detalle`}
        aria-live="polite"
        className={`mt-4 rounded-2xl border-l-4 bg-superficie p-5 shadow-tarjeta ${c.borde}`}
      >
        <p className={`text-sm font-semibold ${c.tinta}`}>
          Situación <span className="cifras">{numero}</span>
          {actual === elegida ? ", la tuya" : ""}
        </p>
        <h3 className="mt-0.5 text-xl font-bold">{s.nombre}</h3>
        <p className="text-sm text-grafito-suave">En la web del BCRA figura como «{s.oficial}».</p>
        <p className="mt-2 text-pretty">{s.significa}</p>
        {s.implica ? <p className="mt-1.5 text-pretty text-grafito-suave">{s.implica}</p> : null}
      </div>
    </div>
  );
}
