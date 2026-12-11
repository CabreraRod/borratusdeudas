// El BCRA informa los nombres en mayúsculas ("BANCO DE LA PROVINCIA DE BUENOS
// AIRES"), que cuestan más de leer. Los pasamos a mayúscula inicial, sin romper
// siglas como BBVA, ICBC, HSBC o YPF.

const SIGLAS = new Set(["SA", "SAU", "SRL", "SAIC", "SCA", "SAS", "NA", "SGR", "ART"]);
const CONECTORES = new Set(["de", "del", "la", "las", "los", "el", "y", "e", "en", "por", "para"]);

function esSigla(p: string): boolean {
  if (p.includes(".") || SIGLAS.has(p)) return true; // S.A., S.R.L., SAU
  if (p.length > 5) return false;
  return !/[AEIOUÁÉÍÓÚ]/.test(p) || /[^AEIOUÁÉÍÓÚ\d]{3}/.test(p);
}

export function nombreLegible(nombre: string): string {
  return nombre
    .trim()
    .split(/\s+/)
    .map((p, i) => {
      const min = p.toLowerCase();
      if (i > 0 && CONECTORES.has(min)) return min;
      if (esSigla(p)) return p;
      return min.replace(/\p{L}/u, (c) => c.toUpperCase()); // "(argentina)" → "(Argentina)"
    })
    .join(" ");
}
