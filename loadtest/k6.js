// Load test de Mi Situación con k6.
//
// Escenarios (elegí con -e ESCENARIO=...):
//   caliente: siempre los mismos 50 CUITs, ya en cache (lo normal en producción
//             cuando una persona recarga o vuelve a consultar).
//   fria:     un CUIT distinto en cada request: cada uno va al "BCRA".
//   plan:     POST /api/v1/plan con 3 deudas (CPU pura, sin IO).
//
// IMPORTANTE: el backend tiene que apuntar al BCRA falso (cmd/fakebcra), nunca
// al real. Ver loadtest/README.md.
//
//   k6 run -e ESCENARIO=caliente loadtest/k6.js

import http from "k6/http";
import { check } from "k6";

const BASE = __ENV.BASE_URL || "http://localhost:8080";
const ESCENARIO = __ENV.ESCENARIO || "caliente";
const DURACION = __ENV.DURACION || "30s";
const RPS = Number(__ENV.RPS || 0); // 0 = carga cerrada con VUs

const PESOS = [5, 4, 3, 2, 7, 6, 5, 4, 3, 2];

/** Arma un CUIL válido a partir de un DNI (prefijo 20, o 23 si da 10). */
function cuil(dni) {
  const cuerpo = String(dni).padStart(8, "0");
  for (const prefijo of ["20", "23"]) {
    const d = prefijo + cuerpo;
    let suma = 0;
    for (let i = 0; i < 10; i++) suma += Number(d[i]) * PESOS[i];
    let dv = 11 - (suma % 11);
    if (dv === 11) dv = 0;
    if (dv !== 10) return d + dv;
  }
  return null;
}

const CALIENTES = Array.from({ length: 50 }, (_, i) => cuil(30_000_000 + i));

const PLAN = JSON.stringify({
  presupuesto: "120000",
  deudas: [
    { id: "Tarjeta Visa", saldo: "450000", pagoMinimo: "22500", tasa: "180", tipoTasa: "CFT" },
    { id: "Préstamo", saldo: "300000", pagoMinimo: "25000", tasa: "95", tipoTasa: "CFT" },
    { id: "Mercado Pago", saldo: "80000", pagoMinimo: "8000", tasa: "120.5", tipoTasa: "TNA" },
  ],
});

export const options = {
  scenarios: {
    principal: RPS
      ? {
          executor: "constant-arrival-rate",
          rate: RPS,
          timeUnit: "1s",
          duration: DURACION,
          preAllocatedVUs: 200,
          maxVUs: 2000,
        }
      : { executor: "constant-vus", vus: Number(__ENV.VUS || 50), duration: DURACION },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    // Criterios del SPEC: < 3 s en frío y < 200 ms en caliente.
    http_req_duration:
      ESCENARIO === "fria" ? ["p(95)<3000"] : ["p(95)<200"],
  },
  summaryTrendStats: ["min", "med", "p(90)", "p(95)", "p(99)", "max"],
};

export function setup() {
  if (ESCENARIO === "caliente") {
    // Calienta la cache antes de medir.
    for (const c of CALIENTES) http.get(`${BASE}/api/v1/situacion/${c}`);
  }
}

export default function () {
  let res;
  if (ESCENARIO === "plan") {
    res = http.post(`${BASE}/api/v1/plan`, PLAN, {
      headers: { "Content-Type": "application/json" },
      tags: { name: "plan" },
    });
  } else {
    const c =
      ESCENARIO === "fria"
        ? cuil(40_000_000 + __VU * 100_000 + __ITER) // nunca se repite
        : CALIENTES[Math.floor(Math.random() * CALIENTES.length)];
    res = http.get(`${BASE}/api/v1/situacion/${c}`, { tags: { name: "situacion" } });
  }
  check(res, { "status 200": (r) => r.status === 200 });
}
