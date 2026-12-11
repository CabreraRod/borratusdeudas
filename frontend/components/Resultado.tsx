"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import type { Entidad, Situacion } from "@/lib/api";
import { nombreLegible } from "@/lib/nombres";
import { fecha, periodoLargo, pesos, plural } from "@/lib/pesos";
import { borrarResultado, useResultado } from "@/lib/sesion";
import { DEMORA_DATOS, MONTOS_EN_MILES, SITUACIONES } from "@/lib/textos";
import { EscalaSituaciones } from "./EscalaSituaciones";
import { Historial } from "./Historial";
import { SituacionChip } from "./Situacion";

export function Resultado() {
  const r = useResultado();
  const router = useRouter();

  useEffect(() => {
    if (r === null) router.replace("/");
  }, [r, router]);

  if (!r) return <p className="pt-16 text-tinta-suave">Cargando…</p>;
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

function Informe({ r }: { r: Situacion }) {
  const v = veredicto(r);
  const peor = r.resumen.peorSituacion.severidad;
  const conAtraso = r.entidades.some((e) => e.situacion.codigo > 1);
  // Primero lo más grave, después lo más grande.
  const entidades = [...r.entidades].sort(
    (a, b) => b.situacion.codigo - a.situacion.codigo || b.montoCentavos - a.montoCentavos,
  );

  return (
    <div className="pt-8">
      <Link href="/" onClick={() => borrarResultado()} className="text-marca-oscura underline underline-offset-4">
        Consultar otro CUIL
      </Link>

      {r.stale ? (
        <p role="status" className="mt-5 rounded-xl border border-aviso-borde bg-aviso p-4">
          <strong>El BCRA no está respondiendo en este momento.</strong> Te mostramos los datos que consultamos el{" "}
          {fecha(r.fetchedAt)}. Pueden no estar actualizados: probá de nuevo más tarde.
        </p>
      ) : null}

      <h1 className="mt-6 text-[2rem] leading-[1.12] font-bold tracking-tight text-balance sm:text-[2.6rem]">
        {v.titulo}
      </h1>
      <p className="mt-3 text-xl text-pretty cifras">{v.detalle}</p>
      {r.periodo ? (
        <details className="mt-3 text-tinta-suave">
          <summary className="cursor-pointer">
            Datos de {periodoLargo(r.periodo)}, lo último que publicó el BCRA.
          </summary>
          <p className="mt-2 max-w-prose">{DEMORA_DATOS}</p>
        </details>
      ) : null}

      {entidades.length > 0 ? (
        <section className="mt-10" aria-labelledby="deudas">
          <h2 id="deudas" className="text-xl font-bold">
            {entidades.length === 1 ? "Tu deuda" : "Tus deudas, una por una"}
          </h2>
          <ul className="mt-3 divide-y divide-linea border-y border-linea">
            {entidades.map((e, i) => (
              <FilaEntidad key={`${e.nombre}-${i}`} e={e} />
            ))}
          </ul>
          <p className="mt-3 text-sm text-tinta-suave">{MONTOS_EN_MILES}</p>
        </section>
      ) : null}

      <section className="mt-10 rounded-2xl bg-marca-clara p-5 sm:p-6" aria-labelledby="que-hago">
        <h2 id="que-hago" className="text-xl font-bold">
          ¿Qué hago ahora?
        </h2>
        <p className="mt-2 max-w-prose text-pretty">
          {entidades.length === 0
            ? "Nada: no figurás con deudas. Si te negaron un crédito, el motivo no es la Central de Deudores."
            : SITUACIONES[peor].hacer}
        </p>
        {entidades.length > 0 ? (
          <Link
            href="/plan"
            className={`mt-4 inline-block rounded-xl px-5 py-3 font-bold no-underline ${
              conAtraso ? "bg-marca text-white hover:bg-marca-oscura" : "border-2 border-marca text-marca-oscura"
            }`}
          >
            {conAtraso ? "Armar mi plan de pagos" : "Armar un plan para cancelar antes"}
          </Link>
        ) : null}
      </section>

      {r.historial.length > 0 ? (
        <section className="mt-10" aria-labelledby="historial">
          <h2 id="historial" className="text-xl font-bold">
            ¿Cómo venías?
          </h2>
          <p className="text-tinta-suave">Tus últimos {r.historial.length} meses.</p>
          <Historial meses={r.historial} />
        </section>
      ) : null}

      <Cheques r={r} />

      <section className="mt-10" aria-labelledby="escala">
        <h2 id="escala" className="text-xl font-bold">
          Qué significa cada situación
        </h2>
        <EscalaSituaciones actual={entidades.length > 0 ? peor : undefined} />
      </section>
    </div>
  );
}

function FilaEntidad({ e }: { e: Entidad }) {
  const s = SITUACIONES[e.situacion.severidad];
  const atrasada = e.situacion.codigo > 1;
  return (
    <li className="py-4">
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <h3 className="font-bold text-lg">{nombreLegible(e.nombre)}</h3>
        <p className="text-lg font-bold cifras">{pesos(e.montoCentavos)}</p>
      </div>
      <div className="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1">
        <SituacionChip severidad={e.situacion.severidad} codigo={e.situacion.codigo} />
        <span className="text-tinta-suave">
          {e.diasAtraso
            ? `${plural(e.diasAtraso, "día", "días")} de atraso`
            : e.enSituacion1Desde
              ? `Al día desde el ${fecha(e.enSituacion1Desde)}`
              : null}
        </span>
      </div>
      {e.indicadores.length > 0 ? (
        <ul className="mt-2 space-y-1">
          {e.indicadores.map((ind) => (
            <li key={ind.codigo} className="flex gap-2 text-[0.95rem]">
              <span aria-hidden className="text-sit-problemas">●</span>
              {ind.explicacion}
            </li>
          ))}
        </ul>
      ) : null}
      {atrasada ? (
        <details className="mt-2">
          <summary className="cursor-pointer text-marca-oscura underline underline-offset-4">
            ¿Qué significa «{s.nombre}»?
          </summary>
          <div className="mt-2 max-w-prose space-y-1.5 border-l-4 border-linea pl-3">
            <p>{s.significa}</p>
            <p>{s.implica}</p>
            <p>
              <strong>Qué hacer:</strong> {s.hacer}
            </p>
          </div>
        </details>
      ) : null}
    </li>
  );
}

function Cheques({ r }: { r: Situacion }) {
  return (
    <section className="mt-10" aria-labelledby="cheques">
      <h2 id="cheques" className="text-xl font-bold">
        Cheques rechazados
      </h2>
      {!r.chequesDisponibles ? (
        <p className="mt-1 text-tinta-suave">No pudimos consultar los cheques ahora. Probá de nuevo más tarde.</p>
      ) : r.cheques.length === 0 ? (
        <p className="mt-1">No tenés cheques rechazados.</p>
      ) : (
        <>
          <p className="mt-1 text-tinta-suave">
            Un cheque rechazado figura hasta que lo pagás y pagás la multa. Pagarlo es lo que más rápido limpia este dato.
          </p>
          <ul className="mt-3 divide-y divide-linea border-y border-linea">
            {r.cheques.map((c) => (
              <li key={`${c.numero}-${c.fechaRechazo}`} className="py-3">
                <div className="flex flex-wrap justify-between gap-x-4">
                  <span className="font-bold">Cheque {c.numero}</span>
                  <span className="font-bold cifras">{pesos(c.montoCentavos)}</span>
                </div>
                <p className="text-tinta-suave">
                  Rechazado el {fecha(c.fechaRechazo)} por «{c.causal.toLowerCase()}».{" "}
                  {c.pagado && c.fechaPago ? `Pagado el ${fecha(c.fechaPago)}.` : "Sin pagar."}{" "}
                  {c.multaPagada ? "Multa pagada." : "Multa sin pagar."}
                </p>
              </li>
            ))}
          </ul>
        </>
      )}
    </section>
  );
}
