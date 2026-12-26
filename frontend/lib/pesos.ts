// Formato y lectura de pesos argentinos. La API trabaja en centavos enteros.

const formato = new Intl.NumberFormat("es-AR", {
  style: "currency",
  currency: "ARS",
  minimumFractionDigits: 0,
  maximumFractionDigits: 2,
});

const formatoExacto = new Intl.NumberFormat("es-AR", {
  style: "currency",
  currency: "ARS",
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

/** 148300000 → "$ 1.483.000". Sin centavos si son cero. */
export function pesos(centavos: number): string {
  return (centavos % 100 === 0 ? formato : formatoExacto).format(centavos / 100);
}

/** Siempre con centavos: "$ 1.483.000,00". */
export function pesosExacto(centavos: number): string {
  return formatoExacto.format(centavos / 100);
}

/**
 * Lee lo que escribe una persona en Argentina y lo pasa al formato de la API
 * ("150000.50"). Acepta "150.000", "150000", "150.000,50", "$ 150.000",
 * "1500,5". Devuelve null si no es un monto claro.
 */
export function leerPesos(texto: string): string | null {
  const t = texto.replace(/[\s$]/g, "");
  if (t === "") return null;
  let entero: string;
  let decimales = "";
  if (/^\d{1,3}(\.\d{3})+(,\d{1,2})?$/.test(t)) {
    // con puntos de miles
    [entero, decimales = ""] = t.replace(/\./g, "").split(",");
  } else if (/^\d+(,\d{1,2})?$/.test(t)) {
    [entero, decimales = ""] = t.split(",");
  } else if (/^\d+\.\d{1,2}$/.test(t)) {
    // "1500.5": un solo punto con 1 o 2 decimales no puede ser de miles
    [entero, decimales] = t.split(".");
  } else {
    return null;
  }
  entero = entero.replace(/^0+(?=\d)/, "");
  if (entero.length > 15) return null;
  return decimales ? `${entero}.${decimales}` : entero;
}

/** 148300000 → "1.483.000": para precargar un campo que ya muestra el "$". */
export function aCampo(centavos: number): string {
  return pesos(centavos).replace(/[$\s]/g, "");
}

const formatoPorcentaje = new Intl.NumberFormat("es-AR", { maximumFractionDigits: 1 });

/** 79.59 → "79,6 %". */
export function porcentaje(v: number): string {
  return `${formatoPorcentaje.format(v)} %`;
}

/** Lee un porcentaje: "96", "96,5", "96.5", "96 %". */
export function leerTasa(texto: string): string | null {
  const t = texto.replace(/[\s%]/g, "").replace(",", ".");
  if (!/^\d{1,5}(\.\d{1,4})?$/.test(t)) return null;
  return t;
}

const mesesLargos = [
  "enero", "febrero", "marzo", "abril", "mayo", "junio",
  "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
];
const mesesCortos = ["ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"];

/** "2026-10" → "octubre de 2026". */
export function periodoLargo(periodo: string): string {
  const [a, m] = periodo.split("-").map(Number);
  return `${mesesLargos[m - 1]} de ${a}`;
}

/** "2026-10" → "oct". */
export function mesCorto(periodo: string): string {
  return mesesCortos[Number(periodo.split("-")[1]) - 1];
}

/** "2023-04-30" → "30/04/2023". */
export function fecha(iso: string): string {
  const [a, m, d] = iso.slice(0, 10).split("-");
  return `${d}/${m}/${a}`;
}

/** Date → "viernes 18 de diciembre". */
export function fechaLarga(d: Date): string {
  return new Intl.DateTimeFormat("es-AR", { weekday: "long", day: "numeric", month: "long" }).format(d).replace(",", "");
}

/** Mes N del plan contado desde hoy: 1 → el mes que viene. */
export function mesDelPlan(n: number, hoy = new Date()): string {
  const d = new Date(hoy.getFullYear(), hoy.getMonth() + n, 1);
  return `${mesesLargos[d.getMonth()]} de ${d.getFullYear()}`;
}

export function plural(n: number, uno: string, varios: string): string {
  return `${n} ${n === 1 ? uno : varios}`;
}
