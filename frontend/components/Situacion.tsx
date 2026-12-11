import type { Severidad } from "@/lib/api";
import { SITUACIONES } from "@/lib/textos";

/**
 * Clases de cada situación. Van escritas completas (no armadas con template
 * strings) para que Tailwind las encuentre.
 * - pleno: el color fuerte, para barras y puntos (nunca como único dato).
 * - claro/tinta: fondo suave con texto oscuro del mismo color (contraste ≥ 6:1).
 */
export const COLOR: Record<Severidad, { pleno: string; claro: string; tinta: string; borde: string }> = {
  ok: { pleno: "bg-sit-ok", claro: "bg-sit-ok-claro", tinta: "text-sit-ok-tinta", borde: "border-sit-ok" },
  leve: { pleno: "bg-sit-leve", claro: "bg-sit-leve-claro", tinta: "text-sit-leve-tinta", borde: "border-sit-leve" },
  problemas: {
    pleno: "bg-sit-problemas",
    claro: "bg-sit-problemas-claro",
    tinta: "text-sit-problemas-tinta",
    borde: "border-sit-problemas",
  },
  alto: { pleno: "bg-sit-alto", claro: "bg-sit-alto-claro", tinta: "text-sit-alto-tinta", borde: "border-sit-alto" },
  irrecuperable: {
    pleno: "bg-sit-irrecuperable",
    claro: "bg-sit-irrecuperable-claro",
    tinta: "text-sit-irrecuperable-tinta",
    borde: "border-sit-irrecuperable",
  },
  sin_info: {
    pleno: "bg-sit-sin-info",
    claro: "bg-sit-sin-info-claro",
    tinta: "text-sit-sin-info-tinta",
    borde: "border-sit-sin-info",
  },
  desconocida: {
    pleno: "bg-sit-sin-info",
    claro: "bg-sit-sin-info-claro",
    tinta: "text-sit-sin-info-tinta",
    borde: "border-sit-sin-info",
  },
};

/** Etiqueta de una situación: número + nombre + color. Nunca solo color. */
export function SituacionChip({ severidad, codigo }: { severidad: Severidad; codigo?: number }) {
  const c = COLOR[severidad];
  return (
    <span
      className={`inline-flex items-center gap-1.5 rounded-full py-0.5 pr-2.5 pl-1 text-sm font-semibold whitespace-nowrap ${c.claro} ${c.tinta}`}
    >
      <span aria-hidden className={`grid size-5 place-items-center rounded-full text-[0.7rem] font-bold text-white cifras ${c.pleno}`}>
        {codigo && codigo <= 6 ? codigo : ""}
      </span>
      {SITUACIONES[severidad].nombre}
    </span>
  );
}

/** El logo: el semáforo en miniatura, cinco tramos de menor a mayor. */
export function Logo({ className = "" }: { className?: string }) {
  const tramos = ["bg-sit-ok", "bg-sit-leve", "bg-sit-problemas", "bg-sit-alto", "bg-sit-irrecuperable"];
  return (
    <span aria-hidden className={`inline-flex h-6 items-end gap-[3px] ${className}`}>
      {tramos.map((t, i) => (
        <span key={t} className={`w-[5px] rounded-[2px] ${t}`} style={{ height: `${40 + i * 15}%` }} />
      ))}
    </span>
  );
}
