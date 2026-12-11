// Textos que explican la Central de Deudores en lenguaje simple.
//
// PENDIENTE (SPEC): validar estos textos contra fuentes oficiales del BCRA
// (Texto ordenado "Clasificación de deudores" y "Régimen Informativo Contable
// Mensual - Deudores del Sistema Financiero") antes de publicar.

import type { Severidad } from "./api";

export type TextoSituacion = {
  /** Nombre corto que se muestra en la etiqueta. */
  nombre: string;
  /** Qué significa, en una oración. */
  significa: string;
  /** Qué consecuencias suele tener. */
  implica: string;
  /** Qué conviene hacer. */
  hacer: string;
};

export const SITUACIONES: Record<Severidad, TextoSituacion> = {
  ok: {
    nombre: "Al día",
    significa: "Pagás en fecha o con menos de 31 días de atraso.",
    implica: "Es la mejor situación posible. Los bancos te ven como buen pagador.",
    hacer: "Seguí pagando en fecha. No hace falta que hagas nada más.",
  },
  leve: {
    nombre: "Atraso leve",
    significa: "Tenés entre 31 y 90 días de atraso.",
    implica: "Todavía tiene arreglo fácil, pero ya te puede costar conseguir un préstamo o una tarjeta nueva.",
    hacer: "Ponete al día cuanto antes: con pagar lo atrasado, al mes siguiente vuelve a figurar al día.",
  },
  problemas: {
    nombre: "Con problemas",
    significa: "Tenés entre 91 y 180 días de atraso.",
    implica: "Es difícil que te den crédito nuevo. Pueden empezar a llamarte de una agencia de cobranzas.",
    hacer: "Hablá con la entidad y pedí un plan de pagos o una refinanciación. Armá abajo un plan con lo que podés pagar por mes.",
  },
  alto: {
    nombre: "Riesgo alto",
    significa: "Tenés entre 181 días y un año de atraso.",
    implica: "La entidad puede iniciar acciones judiciales para cobrar. Conseguir crédito es casi imposible.",
    hacer: "Contactá a la entidad para negociar antes de que pase a juicio. Pedí por escrito el monto total y las opciones de pago.",
  },
  irrecuperable: {
    nombre: "Irrecuperable",
    significa: "Tenés más de un año de atraso, o la entidad considera que no vas a poder pagar.",
    implica: "Es probable que la deuda esté en manos de un estudio de abogados o en juicio.",
    hacer: "Pedí el detalle de la deuda y negociá una quita: muchas veces aceptan menos que el total. Si ya hay juicio, consultá con un abogado o con la defensoría del consumidor.",
  },
  sin_info: {
    nombre: "Sin datos",
    significa: "Ese mes no hubo información de esta deuda.",
    implica: "No es ni bueno ni malo: puede que la entidad no haya informado ese mes.",
    hacer: "",
  },
  desconocida: {
    nombre: "Sin clasificar",
    significa: "El BCRA informó un código que no reconocemos.",
    implica: "",
    hacer: "Revisá este dato en la web oficial del BCRA.",
  },
};

/** El orden de gravedad, para la escala. */
export const ESCALA: Severidad[] = ["ok", "leve", "problemas", "alto", "irrecuperable"];

export const DEMORA_DATOS =
  "El BCRA publica cada mes la información que le mandan los bancos, con unos dos meses de demora. Si pagaste hace poco, todavía no se ve acá.";

export const MONTOS_EN_MILES =
  "En la web del BCRA los montos aparecen en miles de pesos (1.483 quiere decir $ 1.483.000). Acá te los mostramos completos.";

export const AVISO_LEGAL =
  "Consultá solo tu propio CUIL. Datos públicos del BCRA. No es asesoramiento legal ni financiero.";

export const DESPUES_DE_PAGAR = [
  {
    titulo: "Cuándo se actualiza",
    texto: "Cuando terminás de pagar, la entidad lo informa al BCRA en el siguiente informe mensual. Por la demora de publicación, puede tardar unos dos meses en verse acá.",
  },
  {
    titulo: "Pedí el libre deuda",
    texto: "Pedile a la entidad un certificado de libre deuda por escrito. Es tu prueba si el dato no se actualiza.",
  },
  {
    titulo: "El historial sigue visible",
    texto: "Los meses de atraso quedan en tu historial de los últimos 24 meses, aunque ya hayas pagado. Con cada mes al día, el historial mejora.",
  },
  {
    titulo: "Si el dato está mal",
    texto: "Si pagaste y la entidad sigue informando deuda, reclamale primero a la entidad. Si no responde, podés hacer un reclamo ante el BCRA o ante la Agencia de Acceso a la Información Pública.",
  },
];

export const AYUDA_TASA =
  "Está en el resumen de tu tarjeta o en el contrato del préstamo, generalmente abajo de todo y en letra chica. Buscá \"CFT\" (costo financiero total): es la más completa porque incluye impuestos y comisiones. Si no la encontrás, usá la TNA (tasa nominal anual).";
