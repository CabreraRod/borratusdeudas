// Validación de CUIT/CUIL, igual que en el backend (internal/cuit).

const PESOS = [5, 4, 3, 2, 7, 6, 5, 4, 3, 2];

export type ResultadoCuit =
  | { ok: true; digitos: string }
  | { ok: false; motivo: "incompleto" | "largo" | "letras" | "verificador" };

/** Deja solo los dígitos: acepta "20-12345678-6", "20 12345678 6", etc. */
export function soloDigitos(valor: string): string {
  return valor.replace(/\D/g, "");
}

export function digitoVerificador(primeros10: string): number | null {
  let suma = 0;
  for (let i = 0; i < 10; i++) suma += Number(primeros10[i]) * PESOS[i];
  const dv = 11 - (suma % 11);
  if (dv === 11) return 0;
  if (dv === 10) return null; // ese número no puede tener un CUIT válido
  return dv;
}

export function validarCuit(valor: string): ResultadoCuit {
  if (/[a-zA-Z]/.test(valor)) return { ok: false, motivo: "letras" };
  const d = soloDigitos(valor);
  if (d.length < 11) return { ok: false, motivo: "incompleto" };
  if (d.length > 11) return { ok: false, motivo: "largo" };
  if (digitoVerificador(d.slice(0, 10)) !== Number(d[10])) {
    return { ok: false, motivo: "verificador" };
  }
  return { ok: true, digitos: d };
}

/** Formatea mientras se escribe: "2012345" → "20-12345". */
export function formatearCuit(valor: string): string {
  const d = soloDigitos(valor).slice(0, 11);
  if (d.length <= 2) return d;
  if (d.length <= 10) return `${d.slice(0, 2)}-${d.slice(2)}`;
  return `${d.slice(0, 2)}-${d.slice(2, 10)}-${d.slice(10)}`;
}

export const MENSAJE_CUIT: Record<Exclude<ResultadoCuit, { ok: true }>["motivo"], string> = {
  incompleto: "Faltan números: el CUIL tiene 11.",
  largo: "Sobran números: el CUIL tiene 11.",
  letras: "El CUIL lleva solo números.",
  verificador: "El último número no coincide. Revisalo en tu DNI o en un recibo de sueldo.",
};
