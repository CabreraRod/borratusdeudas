import type { Severidad } from "@/lib/api";
import { SITUACIONES } from "@/lib/textos";

// Color + número + texto: nunca solo color, para quien no distingue colores.
export const COLOR: Record<Severidad, { fondo: string; texto: string }> = {
  ok: { fondo: "bg-sit-ok", texto: "text-white" },
  leve: { fondo: "bg-sit-leve", texto: "text-tinta" },
  problemas: { fondo: "bg-sit-problemas", texto: "text-tinta" },
  alto: { fondo: "bg-sit-alto", texto: "text-white" },
  irrecuperable: { fondo: "bg-sit-irrecuperable", texto: "text-white" },
  sin_info: { fondo: "bg-sit-sin-info", texto: "text-tinta" },
  desconocida: { fondo: "bg-sit-sin-info", texto: "text-tinta" },
};

export function SituacionChip({ severidad, codigo }: { severidad: Severidad; codigo?: number }) {
  const c = COLOR[severidad];
  return (
    <span
      className={`inline-flex items-center gap-1.5 rounded-full py-0.5 pl-1 pr-3 text-sm font-bold whitespace-nowrap ${c.fondo} ${c.texto}`}
    >
      {codigo ? (
        <span className="grid size-5 place-items-center rounded-full bg-white/85 text-xs text-tinta cifras">
          {codigo}
        </span>
      ) : null}
      <span className={codigo ? "" : "pl-2"}>{SITUACIONES[severidad].nombre}</span>
    </span>
  );
}
