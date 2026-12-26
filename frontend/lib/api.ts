// Cliente de la API de Mi Situación (backend en Go).

export const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export type Severidad =
  | "ok"
  | "leve"
  | "problemas"
  | "alto"
  | "irrecuperable"
  | "sin_info"
  | "desconocida";

export type SituacionInfo = { codigo: number; etiqueta: string; severidad: Severidad };

export type Entidad = {
  nombre: string;
  situacion: SituacionInfo;
  montoCentavos: number;
  diasAtraso: number | null;
  enSituacion1Desde: string | null;
  indicadores: { codigo: string; explicacion: string }[];
};

export type Situacion = {
  resumen: { totalCentavos: number; cantidadEntidades: number; peorSituacion: SituacionInfo };
  periodo?: string;
  entidades: Entidad[];
  historial: { periodo: string; peorSituacion: SituacionInfo; totalCentavos: number }[];
  cheques: {
    numero: number;
    causal: string;
    fechaRechazo: string;
    montoCentavos: number;
    pagado: boolean;
    fechaPago: string | null;
    multaPagada: boolean;
  }[];
  chequesDisponibles: boolean;
  stale: boolean;
  fetchedAt: string;
  fuente: string;
};

export type PlanPago = { id: string; interesCentavos: number; pagoCentavos: number; saldoCentavos: number };

export type Plan = {
  meses: number;
  interesesTotalesCentavos: number;
  pagadoTotalCentavos: number;
  /** Ids en el orden en que reciben lo que sobra. No es el orden en que se terminan. */
  prioridad?: string[];
  deudas: { id: string; mesSaldada: number; interesesCentavos: number; pagadoCentavos: number }[];
  cronograma: { mes: number; pagos: PlanPago[] }[];
};

export type RespuestaPlan = {
  avalancha: Plan;
  bolaDeNieve: Plan | null;
  bolaDeNieveError?: string;
  ahorroInteresesCentavos: number | null;
};

export type TipoTasa = "TNA" | "CFT" | "TEM";

export type PedidoPlan = {
  presupuesto: string;
  deudas: { id: string; saldo: string; pagoMinimo: string; tasa: string; tipoTasa: TipoTasa }[];
};

export type PedidoOfertas = {
  deuda: string;
  ofertas: { anticipo: string; cuotas: number; valorCuota: string }[];
};

export type OfertaEvaluada = {
  totalCentavos: number;
  /** Total menos deuda: positivo es interés, negativo es quita. */
  diferenciaCentavos: number;
  cuotasCubrenDeuda: number;
  tna: number;
  tea: number;
};

export class ErrorApi extends Error {
  constructor(
    message: string,
    readonly codigo: string,
    readonly status: number,
    readonly presupuestoMinimoCentavos?: number,
  ) {
    super(message);
  }
}

const SIN_CONEXION = new ErrorApi(
  "No pudimos conectarnos. Revisá tu conexión a internet y probá de nuevo.",
  "sin_conexion",
  0,
);

async function pedir<T>(ruta: string, init: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${API_URL}${ruta}`, { ...init, cache: "no-store" });
  } catch {
    throw SIN_CONEXION;
  }
  const cuerpo = await res.json().catch(() => null);
  if (!res.ok) {
    const e = cuerpo?.error;
    throw new ErrorApi(
      e?.message ?? "Algo salió mal de nuestro lado. Probá de nuevo en un rato.",
      e?.code ?? "error_interno",
      res.status,
      e?.presupuestoMinimoCentavos,
    );
  }
  return cuerpo as T;
}

/** El CUIT va en el path del request a nuestra API, nunca en la URL de la página. */
export function consultarSituacion(cuit: string, captcha?: string): Promise<Situacion> {
  return pedir<Situacion>(`/api/v1/situacion/${cuit}`, {
    headers: captcha ? { "X-Turnstile-Token": captcha } : {},
  });
}

export function calcularPlan(pedido: PedidoPlan): Promise<RespuestaPlan> {
  return pedir<RespuestaPlan>("/api/v1/plan", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(pedido),
  });
}

export function evaluarOfertas(pedido: PedidoOfertas): Promise<{ deudaCentavos: number; ofertas: OfertaEvaluada[] }> {
  return pedir("/api/v1/oferta", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(pedido),
  });
}
