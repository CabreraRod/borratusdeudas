"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import type { Entidad, Severidad, Situacion } from "@/lib/api";
import { objetivoPara } from "@/lib/mensajes";
import { nombreLegible } from "@/lib/nombres";
import { fecha, periodoLargo, pesos, plural } from "@/lib/pesos";
import { borrarResultado, useResultado } from "@/lib/sesion";
import { DEMORA_DATOS, ESCALA, MONTOS_EN_MILES, SITUACIONES } from "@/lib/textos";
import { EscalaSituaciones } from "./EscalaSituaciones";
import { Historial } from "./Historial";
import { IconoAviso, IconoCheque, IconoFlecha, IconoVolver } from "./Iconos";
import { contarPorSituacion, MontosPorTramo, SemaforoTuyo } from "./Semaforo";
import { COLOR, SituacionChip } from "./Situacion";

export function Resultado() {
  const r = useResultado();
  const router = useRouter();

  useEffect(() => {
    if (r === null) router.replace("/");
  }, [r, router]);

  if (!r) return <p className="pt-16 text-grafito-suave">Cargando…</p>;
  return <Informe r={r} />;
}

function veredicto(r: Situacion): { titulo: string; detalle: string } {
  const n = r.entidades.length;
  if (n === 0) {
    return {
      titulo: "No tenés deudas informadas en el BCRA.",
      detalle: "Ningún banco, tarjeta ni financiera informó deudas a tu nombre.",
    };
  }
  const conAtraso = r.entidades.filter((e) => e.situacion.codigo > 1).length;
  const total = `Debés ${pesos(r.resumen.totalCentavos)} en ${plural(n, "entidad", "entidades")}.`;
  if (conAtraso === 0) {
    return {
      titulo: n === 1 ? "Estás al día con tu deuda." : "Estás al día con todas tus deudas.",
      detalle: total,
    };
  }
  return {
    titulo:
      conAtraso === n
        ? n === 1
          ? "Tenés atraso en tu deuda."
          : `Tenés atraso en tus ${n} deudas.`
        : `Tenés atraso en ${conAtraso} de tus ${n} deudas.`,
    detalle: `${total} Tu peor situación es «${SITUACIONES[r.resumen.peorSituacion.severidad].nombre}».`,
  };
}

/**
 * El paso siguiente para una deuda. Con más de 90 días de atraso un plan de
 * pagos solo no alcanza: primero hay que hablar con la entidad.
 */
function pasoPara(e: Entidad, indice: number): { texto: string; href: string } | null {
  const objetivo = objetivoPara(e.situacion.severidad);
  if (!objetivo) return null;
  return {
    texto: objetivo === "averiguar" ? "Preguntar a quién le debo y cuánto" : "Pedir un plan de pagos",
    href: `/mensaje?para=${objetivo}&deuda=${indice}`,
  };
}

/** Las deudas agrupadas por situación, de la peor a la mejor. Cada grupo, de mayor a menor monto. */
function grupos(entidades: Entidad[]) {
  const orden: Severidad[] = [...ESCALA].reverse().concat("desconocida", "sin_info");
  return orden
    .map((sev) => ({
      severidad: sev,
      deudas: entidades.filter((e) => e.situacion.severidad === sev).sort((a, b) => b.montoCentavos - a.montoCentavos),
    }))
    .filter((g) => g.deudas.length > 0);
}

function Informe({ r }: { r: Situacion }) {
  const v = veredicto(r);
  const peor = r.resumen.peorSituacion.severidad;
  const sinDeudas = r.entidades.length === 0;
  const conAtraso = r.entidades.some((e) => e.situacion.codigo > 1);
  const tramos = contarPorSituacion(r.entidades);
  const c = COLOR[sinDeudas ? "ok" : peor];
  // El botón principal lleva a resolver la peor deuda (la más grande, si hay varias).
  const primera = grupos(r.entidades).find((g) => g.severidad === peor)?.deudas[0];
  const paso = primera ? pasoPara(primera, r.entidades.indexOf(primera)) : null;

  return (
    <div className="mx-auto max-w-3xl pt-6 sm:pt-10">
      <Link
        href="/"
        onClick={() => borrarResultado()}
        className="-ml-1 inline-flex min-h-11 items-center gap-1 font-medium text-tinta underline-offset-4 hover:underline"
      >
        <IconoVolver className="size-5" />
        Consultar otro CUIL
      </Link>

      {r.stale ? (
        <p role="status" className="mt-4 flex gap-3 rounded-2xl border border-aviso-borde bg-aviso p-4">
          <IconoAviso className="mt-0.5 size-5 shrink-0 text-sit-leve-tinta" />
          <span>
            <strong>El BCRA no está respondiendo en este momento.</strong> Te mostramos los datos que consultamos el{" "}
            {fecha(r.fetchedAt)}. Pueden no estar actualizados: probá de nuevo más tarde.
          </span>
        </p>
      ) : null}

      {/* El veredicto: la tarjeta lleva el color de tu peor situación. */}
      <section aria-labelledby="veredicto" className="mt-4 overflow-hidden rounded-3xl bg-superficie shadow-elevada">
        <div aria-hidden className={`h-2 ${c.pleno}`} />
        <div className="p-6 sm:p-9">
          {!sinDeudas ? <SituacionChip severidad={peor} codigo={r.resumen.peorSituacion.codigo} /> : null}
          <h1
            id="veredicto"
            className="mt-3 text-[2rem] leading-[1.08] font-bold tracking-[-0.02em] sm:text-[2.75rem]"
          >
            {v.titulo}
          </h1>
          <p className="mt-3 text-lg text-pretty cifras sm:text-xl">{v.detalle}</p>

          {!sinDeudas ? (
            <>
              <SemaforoTuyo tramos={tramos} peor={peor} />
              <MontosPorTramo tramos={tramos} />
            </>
          ) : null}

          {r.periodo ? (
            <details className="desplegable mt-6 border-t border-linea pt-4 text-[0.95rem] text-grafito-suave">
              <summary className="inline-flex items-center gap-1">
                <IconoFlecha className="flecha size-4" />
                Datos de {periodoLargo(r.periodo)}, lo último que publicó el BCRA.
              </summary>
              <p className="mt-2 max-w-prose pl-5">{DEMORA_DATOS}</p>
            </details>
          ) : null}
        </div>
      </section>

      {/* Qué hacer: el paso siguiente, en tinta, siempre visible arriba. */}
      <section aria-labelledby="que-hago" className="mt-5 rounded-3xl bg-tinta p-6 text-white sm:p-8">
        <h2 id="que-hago" className="text-xl font-bold text-white">
          ¿Qué hago ahora?
        </h2>
        <p className="mt-2 max-w-prose text-pretty text-white/90">
          {sinDeudas
            ? "Nada: no figurás con deudas. Si te negaron un crédito, el motivo no es la Central de Deudores."
            : SITUACIONES[peor].hacer}
        </p>
        {!sinDeudas ? (
          <>
            <Link
              href={paso?.href ?? "/plan"}
              className="presionable mt-5 inline-flex min-h-12 items-center gap-1.5 rounded-2xl bg-white px-5 py-2.5 font-semibold text-tinta no-underline hover:bg-tinta-clara"
            >
              {paso ? "Preparar el mensaje" : conAtraso ? "Armar mi plan de pagos" : "Armar un plan para cancelar antes"}
              <IconoFlecha className="size-5 shrink-0" />
            </Link>
            <ul className="mt-6 border-t border-white/20 pt-3">
              {paso ? <OtroPaso href="/plan">Planificar todas mis deudas</OtroPaso> : null}
              {conAtraso ? <OtroPaso href="/oferta">Evaluar una oferta del banco</OtroPaso> : null}
              <OtroPaso href="/mensaje?para=corregir">Reclamar un dato que está mal</OtroPaso>
            </ul>
          </>
        ) : null}
      </section>

      {!sinDeudas ? (
        <section className="mt-14" aria-labelledby="deudas">
          <h2 id="deudas" className="text-2xl font-bold">
            {r.entidades.length === 1 ? "Tu deuda" : "Tus deudas, por situación"}
          </h2>
          <p className="mt-1 text-grafito-suave">Primero las más atrasadas.</p>
          <div className="mt-5 space-y-4">
            {grupos(r.entidades).map((g) => (
              <GrupoSituacion key={g.severidad} severidad={g.severidad} deudas={g.deudas} todas={r.entidades} />
            ))}
          </div>
          <p className="mt-4 text-sm text-grafito-suave">{MONTOS_EN_MILES}</p>
        </section>
      ) : null}

      {r.historial.length > 0 ? (
        <section className="mt-14" aria-labelledby="historial">
          <h2 id="historial" className="text-2xl font-bold">
            ¿Cómo venías?
          </h2>
          <p className="mt-1 text-grafito-suave">Tus últimos {r.historial.length} meses.</p>
          <Historial meses={r.historial} />
        </section>
      ) : null}

      <Cheques r={r} />

      <section className="mt-14" aria-labelledby="escala">
        <h2 id="escala" className="text-2xl font-bold">
          Qué significa cada situación
        </h2>
        <EscalaSituaciones actual={sinDeudas ? undefined : peor} />
      </section>
    </div>
  );
}

function OtroPaso({ href, children }: { href: string; children: React.ReactNode }) {
  return (
    <li>
      <Link
        href={href}
        className="flex min-h-12 items-center justify-between gap-3 font-medium text-white underline-offset-4 hover:underline"
      >
        {children}
        <IconoFlecha className="size-4 shrink-0" />
      </Link>
    </li>
  );
}

/**
 * Un grupo de deudas en la misma situación. Los grupos con atraso arrancan
 * abiertos; "al día" arranca cerrado porque no pide nada de la persona.
 */
function GrupoSituacion({ severidad, deudas, todas }: { severidad: Severidad; deudas: Entidad[]; todas: Entidad[] }) {
  const s = SITUACIONES[severidad];
  const c = COLOR[severidad];
  const total = deudas.reduce((t, e) => t + e.montoCentavos, 0);
  const atrasada = ESCALA.indexOf(severidad) > 0;

  return (
    <details open={atrasada} className="desplegable group overflow-hidden rounded-2xl bg-superficie shadow-tarjeta">
      <summary className={`flex min-h-14 items-center gap-3 border-l-[6px] px-4 py-3 sm:px-5 ${c.borde}`}>
        <IconoFlecha className="flecha size-5 shrink-0 text-grafito-suave" />
        <span className="min-w-0 flex-1">
          <span className={`block font-bold ${c.tinta}`}>{s.nombre}</span>
          <span className="block text-sm text-grafito-suave">{plural(deudas.length, "deuda", "deudas")}</span>
        </span>
        <span className="font-bold text-tinta cifras">{pesos(total)}</span>
      </summary>

      <div className="border-t border-linea">
        {atrasada ? (
          <div className={`px-5 py-4 text-[0.95rem] sm:px-6 ${c.claro}`}>
            <p className="text-pretty">
              {s.significa} {s.implica}
            </p>
            <p className="mt-1.5 text-pretty">
              <strong className="text-tinta">Qué hacer:</strong> {s.hacer}
            </p>
          </div>
        ) : null}
        <ul className="divide-y divide-linea">
          {deudas.map((e, i) => (
            <FilaEntidad key={`${e.nombre}-${i}`} e={e} paso={pasoPara(e, todas.indexOf(e))} />
          ))}
        </ul>
      </div>
    </details>
  );
}

function FilaEntidad({ e, paso }: { e: Entidad; paso: ReturnType<typeof pasoPara> }) {
  return (
    <li className="px-5 py-3.5 sm:px-6">
      <div className="flex items-baseline justify-between gap-4">
        <h3 className="min-w-0 text-base font-semibold text-grafito">{nombreLegible(e.nombre)}</h3>
        <p className="shrink-0 font-semibold text-tinta cifras">{pesos(e.montoCentavos)}</p>
      </div>
      {e.diasAtraso || e.enSituacion1Desde ? (
        <p className="mt-0.5 text-sm text-grafito-suave">
          {e.diasAtraso
            ? `${plural(e.diasAtraso, "día", "días")} de atraso`
            : `Al día desde el ${fecha(e.enSituacion1Desde!)}`}
        </p>
      ) : null}
      {e.indicadores.length > 0 ? (
        <ul className="mt-2 space-y-1">
          {e.indicadores.map((ind) => (
            <li key={ind.codigo} className="flex gap-2 text-[0.92rem]">
              <IconoAviso className="mt-0.5 size-4 shrink-0 text-sit-problemas-tinta" />
              {ind.explicacion}
            </li>
          ))}
        </ul>
      ) : null}
      {paso ? (
        <Link
          href={paso.href}
          className="mt-1 inline-flex min-h-11 items-center gap-1 text-[0.95rem] font-semibold text-tinta underline underline-offset-4"
        >
          {paso.texto}
          <span className="sr-only"> a {nombreLegible(e.nombre)}</span>
          <IconoFlecha className="size-4 shrink-0" />
        </Link>
      ) : null}
    </li>
  );
}

function Cheques({ r }: { r: Situacion }) {
  return (
    <section className="mt-14" aria-labelledby="cheques">
      <h2 id="cheques" className="flex items-center gap-2.5 text-2xl font-bold">
        <IconoCheque className="size-7 text-grafito-suave" />
        Cheques rechazados
      </h2>
      {!r.chequesDisponibles ? (
        <p className="mt-2 text-grafito-suave">No pudimos consultar los cheques ahora. Probá de nuevo más tarde.</p>
      ) : r.cheques.length === 0 ? (
        <p className="mt-2">No tenés cheques rechazados.</p>
      ) : (
        <>
          <p className="mt-2 max-w-prose text-grafito-suave">
            Cuanto antes lo pagues, antes se borra. Si lo pagás dentro de los 15 días del rechazo, sale en un par de días
            hábiles. Entre los 16 y los 90 días, sale al año del pago; después de eso, a los dos años. Si no lo pagás, queda
            5 años. En todos los casos también hay que pagar la multa.
          </p>
          <ul className="mt-4 divide-y divide-linea overflow-hidden rounded-2xl bg-superficie shadow-tarjeta">
            {r.cheques.map((ch) => (
              <li key={`${ch.numero}-${ch.fechaRechazo}`} className="px-5 py-3.5">
                <div className="flex flex-wrap justify-between gap-x-4">
                  <span className="font-semibold">Cheque {ch.numero}</span>
                  <span className="font-semibold text-tinta cifras">{pesos(ch.montoCentavos)}</span>
                </div>
                <p className="text-sm text-grafito-suave">
                  Rechazado el {fecha(ch.fechaRechazo)} por «{ch.causal.toLowerCase()}».{" "}
                  {ch.pagado && ch.fechaPago ? `Pagado el ${fecha(ch.fechaPago)}.` : "Sin pagar."}{" "}
                  {ch.multaPagada ? "Multa pagada." : "Multa sin pagar."}
                </p>
              </li>
            ))}
          </ul>
        </>
      )}
    </section>
  );
}
