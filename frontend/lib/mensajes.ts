// Mensajes listos para mandarle a la entidad. Lógica pura: arma texto, no
// guarda ni manda nada. El nombre y el DNI quedan entre corchetes para que la
// persona los complete al enviarlo: nunca los pedimos.
//
// Fuentes (consultadas en diciembre de 2026):
// - Correcciones: se reclama primero a la entidad, que tiene 10 días hábiles
//   para responder; después, al BCRA (Ley 25.326).
//   https://www.bcra.gob.ar/corregir-datos-desactualizados-en-la-central-de-deudores/
// - Cobranzas, libre deuda y trato: mismo recorrido y mismo plazo.
//   https://www.bcra.gob.ar/reclamo-productos-servicios-financieros/
// - Trato digno y cobranzas que simulan ser judiciales: Ley 24.240, art. 8 bis.
// - Reconocer una deuda reinicia la prescripción: Código Civil y Comercial,
//   art. 2545. Plazos: 5 años en general (art. 2560) y 3 para las acciones
//   ordinarias de tarjetas de crédito (Ley 25.065, art. 47).

import type { Severidad } from "./api";

export type Objetivo = "averiguar" | "refinanciar" | "quita" | "corregir" | "libre-deuda" | "trato";

type Datos = { entidad: string; monto?: string };

type Tipo = {
  /** Lo que la persona quiere lograr, dicho como lo diría ella. */
  titulo: string;
  ayuda: string;
  /** Si hace falta un monto, cómo se pregunta. */
  pideMonto?: { etiqueta: string; ayuda: string };
  /** Escribir esto puede tomarse como reconocer la deuda. */
  reconoce: boolean;
  cuerpo: (d: Datos) => string;
  despues: string[];
  /** Dónde seguir si la entidad no responde. */
  reclamo: { texto: string; url: string };
};

const RECLAMO_CENTRAL = {
  texto: "Pedir la corrección al BCRA",
  url: "https://www.bcra.gob.ar/rectificacion-supresion-central-deudores/",
};
const RECLAMO_SERVICIOS = {
  texto: "Reclamar ante el BCRA",
  url: "https://www.bcra.gob.ar/reclamo-productos-servicios-financieros/",
};

const GUARDAR = "Mandalo por un canal oficial de la entidad y guardá el número de reclamo.";

export const MENSAJES: Record<Objetivo, Tipo> = {
  averiguar: {
    titulo: "Saber a quién le debo y cuánto",
    ayuda: "Para deudas viejas, vendidas o que no reconocés. No dice que la deuda sea tuya.",
    reconoce: false,
    cuerpo: ({ entidad }) => `Figuro en la Central de Deudores del BCRA con una deuda informada por ${entidad}.

Les pido que me informen por escrito:
1. Quién es el acreedor actual y, si la deuda fue cedida, desde cuándo.
2. De qué producto se trata y en qué fecha dejó de pagarse.
3. El monto total que reclaman, separando capital, intereses y gastos.
4. Si hay un juicio iniciado y, en ese caso, el juzgado y el número de expediente.

Este pedido es solo de información: no reconozco la deuda ni renuncio a ningún derecho.`,
    despues: [
      GUARDAR,
      "No pagues nada hasta tener la respuesta por escrito.",
      "Si te contestan que hay un juicio, consultá con un abogado antes de seguir.",
    ],
    reclamo: RECLAMO_SERVICIOS,
  },
  refinanciar: {
    titulo: "Pedir un plan de pagos",
    ayuda: "Para ponerte al día en cuotas que puedas sostener.",
    pideMonto: { etiqueta: "¿Cuánto podés pagar por mes?", ayuda: "Un monto que puedas sostener todos los meses." },
    reconoce: true,
    cuerpo: ({ entidad, monto }) => `Quiero regularizar mi deuda con ${entidad}. Puedo pagar hasta ${monto ?? "[monto]"} por mes.

Les pido que me manden una propuesta por escrito con:
1. El monto total que reclaman hoy, separando capital, intereses y gastos.
2. El anticipo, si hay, la cantidad de cuotas y el valor de cada una.
3. El costo financiero total (CFT).
4. Cuándo van a informar la refinanciación al BCRA.

No acepto débitos ni refinanciaciones automáticas hasta confirmar una propuesta por escrito.`,
    despues: [
      GUARDAR,
      "Cuando te contesten, cargá la oferta en «¿Me conviene?» para ver cuánto te cobran de verdad.",
      "No aceptes una cuota que no puedas sostener: si se cae el plan, volvés a empezar.",
    ],
    reclamo: RECLAMO_SERVICIOS,
  },
  quita: {
    titulo: "Ofrecer un pago único y cerrar la deuda",
    ayuda: "Para cuando podés juntar una parte y querés negociar una quita.",
    pideMonto: { etiqueta: "¿Cuánto podés ofrecer en un solo pago?", ayuda: "Empezá por menos de lo que tenés: es una negociación." },
    reconoce: true,
    cuerpo: ({ entidad, monto }) => `Les propongo cancelar en forma total y definitiva la deuda que informa ${entidad} con un único pago de ${monto ?? "[monto]"}.

Si aceptan, necesito que me confirmen por escrito, antes de pagar:
1. El monto exacto, la fecha límite y la cuenta oficial donde se paga.
2. Que con ese pago la deuda queda cancelada en su totalidad, sin saldo pendiente.
3. Que me van a entregar el libre deuda y a informar la cancelación al BCRA.

Esta propuesta no implica reconocer el monto que reclaman.`,
    despues: [
      GUARDAR,
      "No pagues hasta tener la aceptación por escrito.",
      "Pagá solo a una cuenta a nombre de la entidad o del acreedor confirmado, nunca a la de una persona.",
      "Guardá el comprobante junto con la aceptación.",
    ],
    reclamo: RECLAMO_SERVICIOS,
  },
  corregir: {
    titulo: "Corregir un dato que está mal",
    ayuda: "Porque ya pagaste, el monto no es ese o la deuda no es tuya.",
    reconoce: false,
    cuerpo: ({ entidad }) => `En la Central de Deudores del BCRA figura una deuda a mi nombre informada por ${entidad} que es incorrecta.

El motivo es: [contá qué está mal, por ejemplo: la pagué el 10/08 y adjunto el comprobante].

Con base en la Ley 25.326 de Protección de los Datos Personales, les pido que rectifiquen o supriman ese dato, que informen la corrección al BCRA y que me respondan por escrito con el número de este reclamo.`,
    despues: [
      "Antes de reclamar, fijate de qué mes son los datos: si pagaste después, todavía no se ve.",
      "Adjuntá los comprobantes y guardá el número de reclamo.",
    ],
    reclamo: RECLAMO_CENTRAL,
  },
  "libre-deuda": {
    titulo: "Pedir el libre deuda",
    ayuda: "Para cuando terminaste de pagar. Es tu prueba.",
    reconoce: false,
    cuerpo: ({ entidad }) => `Cancelé la totalidad de mi deuda con ${entidad} el [fecha del último pago].

Les pido que me entreguen el certificado de libre deuda y que informen la cancelación al BCRA en el próximo informe mensual.`,
    despues: [
      "Guardá el libre deuda para siempre, junto con los comprobantes.",
      "Volvé a consultar tu situación en dos meses para ver si se actualizó.",
    ],
    reclamo: RECLAMO_SERVICIOS,
  },
  trato: {
    titulo: "Frenar un maltrato en la cobranza",
    ayuda: "Llamados a tu trabajo o a tu familia, amenazas, cartas que parecen de un juzgado.",
    reconoce: false,
    cuerpo: ({ entidad }) => `Reclamo por el trato recibido en la gestión de cobranza de una deuda que informa ${entidad}.

Los hechos son: [contá qué pasó, con fechas, horarios y números de teléfono].

El artículo 8 bis de la Ley 24.240 de Defensa del Consumidor obliga a dar un trato digno, prohíbe las conductas vergonzantes, vejatorias o intimidatorias, y prohíbe los reclamos extrajudiciales con apariencia de reclamo judicial.

Les pido que cesen esas conductas, que se comuniquen conmigo solo por escrito y que me respondan con el número de este reclamo.

Este mensaje no implica reconocer la deuda.`,
    despues: [
      GUARDAR,
      "Guardá capturas, audios y el registro de llamadas.",
      "También podés denunciar en Defensa del Consumidor.",
    ],
    reclamo: RECLAMO_SERVICIOS,
  },
};

export const OBJETIVOS = Object.keys(MENSAJES) as Objetivo[];

export function esObjetivo(v: string | null): v is Objetivo {
  return v !== null && Object.hasOwn(MENSAJES, v);
}

export function armarMensaje(objetivo: Objetivo, d: Datos): string {
  // "Banco X S.A." al final de una oración dejaría dos puntos seguidos.
  const cuerpo = MENSAJES[objetivo].cuerpo(d).replace(/\.\.(?!\.)/g, ".");
  return `Hola. Soy [tu nombre y apellido], DNI [tu número].

${cuerpo}

Gracias.`;
}

/** El pedido que más sirve según qué tan atrasada está la deuda. */
export function objetivoPara(s: Severidad): Objetivo | null {
  if (s === "problemas" || s === "alto") return "refinanciar";
  if (s === "irrecuperable") return "averiguar";
  return null;
}

/** Suma días de lunes a viernes. No conoce los feriados. */
export function sumarHabiles(desde: Date, dias: number): Date {
  const d = new Date(desde.getFullYear(), desde.getMonth(), desde.getDate());
  while (dias > 0) {
    d.setDate(d.getDate() + 1);
    if (d.getDay() !== 0 && d.getDay() !== 6) dias--;
  }
  return d;
}
