// Textos que explican la Central de Deudores en lenguaje simple.
//
// Validados contra las fuentes oficiales del BCRA (diciembre 2026):
// - Texto ordenado "Clasificación de deudores" (al 29/05/26), sección 7:
//   niveles de la cartera de consumo y vivienda, y cuántas cuotas de una
//   refinanciación hay que pagar para subir de nivel.
//   https://www.bcra.gob.ar/archivos/Pdfs/texord/t-cladeu.pdf
// - Texto ordenado "Centrales de información" (al 22/10/2026): montos en
//   miles de pesos, 24 meses de historial y baja de cheques rechazados.
//   https://www.bcra.gob.ar/archivos/Pdfs/Texord/t-ceninf.pdf
// - "Conocer qué es la Central de Deudores", página del BCRA para el público.
//   https://www.bcra.gob.ar/conocer-que-es-la-central-de-deudores/
// La clasificación no depende solo de los días de atraso (también cuentan
// quiebras, concursos y refinanciaciones): los textos lo dicen así.

import type { Severidad } from "./api";

export type TextoSituacion = {
  /** Nombre corto que se muestra en la etiqueta. */
  nombre: string;
  /** Cómo la llama el BCRA en su propia consulta, para poder comparar. */
  oficial: string;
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
    oficial: "Normal",
    significa: "Pagás en fecha o con hasta 31 días de atraso.",
    implica: "Es la mejor situación posible. Figurar en la Central de Deudores no es malo: también se informan las deudas que van al día.",
    hacer: "Seguí pagando en fecha. No hace falta que hagas nada más.",
  },
  leve: {
    nombre: "Atraso leve",
    oficial: "Riesgo bajo",
    significa: "Tenés más de 31 y hasta 90 días de atraso.",
    implica: "Todavía tiene arreglo fácil, pero ya te puede costar conseguir un préstamo o una tarjeta nueva.",
    hacer: "Ponete al día cuanto antes. Cuando pagás lo atrasado, la entidad lo informa en su reporte del mes y volvés a figurar al día. Si en cambio refinanciás, volvés a «Al día» después de pagar a tiempo la primera cuota.",
  },
  problemas: {
    nombre: "Con problemas",
    oficial: "Riesgo medio",
    significa: "Tenés más de 90 y hasta 180 días de atraso.",
    implica: "Es difícil que te den crédito nuevo. Pueden empezar a llamarte de una agencia de cobranzas.",
    hacer: "Hablá con la entidad y pedí un plan de pagos o una refinanciación. Si refinanciás, subís un escalón después de pagar a tiempo 2 cuotas seguidas. Armá un plan con lo que podés pagar por mes.",
  },
  alto: {
    nombre: "Riesgo alto",
    oficial: "Riesgo alto",
    significa: "Tenés más de 180 días y hasta un año de atraso, o pediste concurso preventivo.",
    implica: "La entidad puede iniciar acciones judiciales para cobrar. Conseguir crédito es casi imposible.",
    hacer: "Contactá a la entidad para negociar antes de que pase a juicio. Pedí por escrito el monto total y las opciones de pago. Si refinanciás, subís un escalón después de pagar a tiempo 3 cuotas seguidas.",
  },
  irrecuperable: {
    nombre: "Irrecuperable",
    oficial: "Irrecuperable",
    significa: "Tenés más de un año de atraso, o la entidad considera que es muy difícil que pagues, por ejemplo por una quiebra.",
    implica: "Es probable que la deuda esté en manos de un estudio de abogados o en juicio. También puede haber sido vendida a otra empresa, que es la que ahora te cobra.",
    hacer: "Antes de pagar, confirmá por canales oficiales quién es el acreedor actual y cuánto debés: pedilo por escrito. Después negociá una quita: muchas veces aceptan menos que el total. Si ya hay juicio, consultá con un abogado o con la defensoría del consumidor.",
  },
  sin_info: {
    nombre: "Sin datos",
    oficial: "Sin información",
    significa: "Ese mes no hubo información de esta deuda.",
    implica: "No es ni bueno ni malo: puede que la entidad no haya informado ese mes.",
    hacer: "",
  },
  desconocida: {
    nombre: "Sin clasificar",
    oficial: "Código no reconocido",
    significa: "El BCRA informó un código que no reconocemos.",
    implica: "",
    hacer: "Revisá este dato en la web oficial del BCRA.",
  },
};

/** El orden de gravedad, para la escala. */
export const ESCALA: Severidad[] = ["ok", "leve", "problemas", "alto", "irrecuperable"];

export const DEMORA_DATOS =
  "El BCRA publica cada mes la información que le mandan los bancos, con unos dos meses de demora. Si pagaste hace poco, todavía no se ve acá: va a aparecer en una actualización posterior.";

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
    texto: "Los meses de atraso quedan en tu historial de los últimos 24 meses, aunque ya hayas pagado. Que se vean no quiere decir que la deuda siga vigente, y con cada mes al día el historial mejora.",
  },
  {
    titulo: "Si el dato está mal",
    texto: "Si pagaste y la entidad sigue informando deuda, hacé un reclamo formal ante esa entidad y guardá el número de reclamo y la respuesta. Si no te responde, podés reclamar ante el BCRA o ante la Agencia de Acceso a la Información Pública, que protege tus datos personales.",
  },
  {
    titulo: "El Veraz no es el BCRA",
    texto: "Las empresas privadas de informes, como Veraz o Nosis, son otra cosa: el BCRA no las maneja. Si el dato está mal ahí, el reclamo es ante esa empresa.",
  },
];

export const AYUDA_TASA =
  "Está en el resumen de tu tarjeta o en el contrato del préstamo, generalmente abajo de todo y en letra chica. Buscá \"CFT\" (costo financiero total): es la más completa porque incluye impuestos y comisiones. Si no la encontrás, usá la TNA (tasa nominal anual).";
