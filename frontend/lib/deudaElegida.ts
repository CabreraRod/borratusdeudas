"use client";

import { useSearchParams } from "next/navigation";
import type { Entidad } from "./api";
import { useResultado } from "./sesion";

/**
 * La deuda con la que se llegó desde el resultado. En la URL va solo su
 * posición en la lista ("?deuda=2"), nunca la entidad ni el monto.
 */
export function useDeudaElegida(): { entidades: Entidad[]; indice: number } {
  const entidades = useResultado()?.entidades ?? [];
  const crudo = useSearchParams().get("deuda");
  const n = crudo !== null && /^\d{1,3}$/.test(crudo) ? Number(crudo) : -1;
  return { entidades, indice: n < entidades.length ? n : -1 };
}
