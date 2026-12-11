import type { Severidad } from "@/lib/api";
import { ESCALA, SITUACIONES } from "@/lib/textos";
import { COLOR } from "./Situacion";

/** La escala 1–5 en una columna; marca dónde está la persona si se pasa `actual`. */
export function EscalaSituaciones({ actual }: { actual?: Severidad }) {
  return (
    <ol className="mt-5 grid gap-px overflow-hidden rounded-xl border border-linea bg-linea">
      {ESCALA.map((sev, i) => {
        const c = COLOR[sev];
        const esta = sev === actual;
        return (
          <li key={sev} className={`flex gap-3 p-3 ${esta ? "bg-marca-clara" : "bg-superficie"}`}>
            <span
              aria-hidden
              className={`grid size-8 shrink-0 place-items-center rounded-lg font-bold cifras ${c.fondo} ${c.texto}`}
            >
              {i + 1}
            </span>
            <div>
              <p className="font-bold">
                {SITUACIONES[sev].nombre}
                {esta ? <span className="ml-2 text-sm font-normal text-marca-oscura">(tu peor situación)</span> : null}
              </p>
              <p className="text-tinta-suave text-[0.95rem]">{SITUACIONES[sev].significa}</p>
            </div>
          </li>
        );
      })}
    </ol>
  );
}
