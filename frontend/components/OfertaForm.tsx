"use client";

import Link from "next/link";
import { useRef, useState } from "react";
import { ErrorApi, evaluarOfertas, type OfertaEvaluada } from "@/lib/api";
import { useDeudaElegida } from "@/lib/deudaElegida";
import { nombreLegible } from "@/lib/nombres";
import { aCampo, leerPesos, pesos, plural, porcentaje } from "@/lib/pesos";
import { AvisoDemora, useDespertarServidor } from "./AvisoDemora";
import { Campo } from "./Campo";
import { Girador } from "./Girador";
import { IconoMas, IconoX } from "./Iconos";

type Oferta = { anticipo: string; cuotas: string; valor: string };
type Calculo = { deuda: number; ofertas: (OfertaEvaluada & { cuotas: number; valorCentavos: number })[] };

const VACIA: Oferta = { anticipo: "", cuotas: "", valor: "" };
const LETRAS = ["A", "B", "C"];

const ANTES_DE_ACEPTAR = [
  "Pedí la propuesta por escrito, con el total, las cuotas y el CFT.",
  "Confirmá que cancela la deuda anterior entera, sin saldo pendiente.",
  "Verificá que quien te la ofrece sea la entidad: llamá vos a un canal oficial.",
  "Elegí una cuota que puedas sostener aunque tengas un mes malo.",
];

export function OfertaForm() {
  const { entidades, indice } = useDeudaElegida();
  const e = entidades[indice];
  // La key vuelve a armar el formulario cuando aparece la deuda elegida.
  return (
    <Formulario
      key={e ? indice : "nueva"}
      deudaInicial={e ? aCampo(e.montoCentavos) : ""}
      entidad={e ? nombreLegible(e.nombre) : undefined}
    />
  );
}

/**
 * El formulario en blanco, para el HTML estático: la deuda elegida viene en la
 * URL y recién se conoce en el navegador. Sin esto la página llega vacía y
 * salta al cargar.
 */
export function OfertaFormInicial() {
  return <Formulario deudaInicial="" />;
}

function Formulario({ deudaInicial, entidad }: { deudaInicial: string; entidad?: string }) {
  const [deuda, setDeuda] = useState(deudaInicial);
  const [ofertas, setOfertas] = useState<Oferta[]>([VACIA]);
  const [errores, setErrores] = useState<Record<string, string>>({});
  const [errorGeneral, setErrorGeneral] = useState<string | null>(null);
  const [calculo, setCalculo] = useState<Calculo | null>(null);
  const [cargando, setCargando] = useState(false);
  const resultadoRef = useRef<HTMLDivElement>(null);
  useDespertarServidor();

  // Un resultado viejo al lado de números nuevos confunde: se borra al editar.
  function cambio() {
    setCalculo(null);
    setErrores({});
    setErrorGeneral(null);
  }

  function cambiar(i: number, campo: keyof Oferta, v: string) {
    setOfertas((os) => os.map((o, j) => (i === j ? { ...o, [campo]: v } : o)));
    cambio();
  }

  async function calcular(ev: React.FormEvent) {
    ev.preventDefault();
    setErrorGeneral(null);
    const errs: Record<string, string> = {};
    const d = leerPesos(deuda);
    if (!d || Number(d) === 0) errs.deuda = "Poné cuánto te reclaman hoy, por ejemplo 800.000.";
    const pedido = ofertas.map((o, i) => {
      const anticipo = o.anticipo.trim() === "" ? "0" : leerPesos(o.anticipo);
      const valor = leerPesos(o.valor);
      const cuotas = /^\d{1,3}$/.test(o.cuotas.trim()) ? Number(o.cuotas) : 0;
      if (cuotas < 1 || cuotas > 360) errs[`${i}.cuotas`] = "Poné cuántas cuotas son, por ejemplo 12.";
      if (!valor || Number(valor) === 0) errs[`${i}.valor`] = "Poné el valor de cada cuota, por ejemplo 95.000.";
      if (anticipo === null) errs[`${i}.anticipo`] = "Escribilo con números, por ejemplo 50.000.";
      else if (d && Number(anticipo) >= Number(d)) errs[`${i}.anticipo`] = "Tiene que ser menos que la deuda.";
      return { anticipo: anticipo ?? "", cuotas, valorCuota: valor ?? "" };
    });
    setErrores(errs);
    if (Object.keys(errs).length > 0) {
      setErrorGeneral("Revisá los datos marcados en rojo.");
      return;
    }
    setCargando(true);
    try {
      const r = await evaluarOfertas({ deuda: d!, ofertas: pedido });
      setCalculo({
        deuda: r.deudaCentavos,
        ofertas: r.ofertas.map((o, i) => ({
          ...o,
          cuotas: pedido[i].cuotas,
          valorCentavos: Math.round(Number(pedido[i].valorCuota) * 100),
        })),
      });
      requestAnimationFrame(() => resultadoRef.current?.focus());
    } catch (err) {
      setErrorGeneral(err instanceof ErrorApi ? err.message : "Algo salió mal. Probá de nuevo.");
    } finally {
      setCargando(false);
    }
  }

  return (
    <>
      <form onSubmit={calcular} noValidate className="mt-8 rounded-3xl bg-superficie p-6 shadow-elevada sm:p-8">
        <Campo
          id="deuda"
          etiqueta={entidad ? `¿Cuánto te reclama hoy ${entidad}?` : "¿Cuánto te reclaman hoy?"}
          ayuda={
            entidad
              ? "Pusimos lo que informó el BCRA. Si la entidad te dice otro número, usá ese."
              : "Lo que tendrías que pagar para cancelar todo hoy."
          }
          valor={deuda}
          error={errores.deuda}
          onChange={(v) => {
            setDeuda(v);
            cambio();
          }}
          prefijo="$"
          grande
        />

        {ofertas.map((o, i) => (
          <fieldset key={i} className="mt-7 border-t border-linea pt-5">
            <legend className="float-left text-lg font-bold text-tinta">
              {ofertas.length === 1 ? "Lo que te ofrecen" : `Oferta ${LETRAS[i]}`}
            </legend>
            {ofertas.length > 1 ? (
              <button
                type="button"
                onClick={() => {
                  setOfertas((os) => os.filter((_, j) => j !== i));
                  cambio();
                }}
                aria-label={`Quitar la oferta ${LETRAS[i]}`}
                className="presionable float-right -mt-2 -mr-2 grid size-11 place-items-center rounded-full text-grafito-suave hover:bg-fondo hover:text-tinta"
              >
                <IconoX className="size-5" />
              </button>
            ) : null}
            <div className="clear-both grid gap-4 pt-3 sm:grid-cols-3">
              <Campo
                id={`cuotas-${i}`}
                etiqueta="Cantidad de cuotas"
                valor={o.cuotas}
                error={errores[`${i}.cuotas`]}
                onChange={(v) => cambiar(i, "cuotas", v)}
                entero
              />
              <Campo
                id={`valor-${i}`}
                etiqueta="Valor de cada cuota"
                valor={o.valor}
                error={errores[`${i}.valor`]}
                onChange={(v) => cambiar(i, "valor", v)}
                prefijo="$"
              />
              <Campo
                id={`anticipo-${i}`}
                etiqueta="Anticipo, si hay"
                valor={o.anticipo}
                error={errores[`${i}.anticipo`]}
                onChange={(v) => cambiar(i, "anticipo", v)}
                prefijo="$"
              />
            </div>
          </fieldset>
        ))}

        {ofertas.length < LETRAS.length ? (
          <button
            type="button"
            onClick={() => {
              setOfertas((os) => [...os, VACIA]);
              cambio();
            }}
            className="presionable mt-5 inline-flex min-h-11 items-center gap-1.5 font-semibold text-tinta underline-offset-4 hover:underline"
          >
            <IconoMas className="size-5" />
            Comparar con otra oferta
          </button>
        ) : null}

        <button
          type="submit"
          disabled={cargando}
          aria-busy={cargando}
          className="presionable mt-5 flex min-h-14 w-full items-center justify-center gap-2.5 rounded-2xl bg-tinta px-6 text-lg font-semibold text-white hover:bg-tinta-hover disabled:cursor-progress"
        >
          {cargando ? (
            <>
              <Girador />
              Calculando…
            </>
          ) : (
            "Ver cuánto me cobran"
          )}
        </button>
        {cargando ? <AvisoDemora /> : null}
        <p role="alert" className="mt-3 font-semibold text-error empty:hidden">
          {errorGeneral}
        </p>
      </form>

      <div ref={resultadoRef} tabIndex={-1} className="outline-none">
        {calculo ? <Resultado c={calculo} /> : null}
      </div>
    </>
  );
}

function Resultado({ c }: { c: Calculo }) {
  const varias = c.ofertas.length > 1;
  return (
    <section className="mt-10" aria-label="Cuánto te cobran">
      {varias ? <Comparacion ofertas={c.ofertas} /> : null}
      <div className="space-y-5">
        {c.ofertas.map((o, i) => (
          <Tarjeta key={i} o={o} deuda={c.deuda} nombre={varias ? `Oferta ${LETRAS[i]}` : undefined} />
        ))}
      </div>

      <section className="mt-12" aria-labelledby="antes">
        <h2 id="antes" className="text-2xl font-bold">
          Antes de aceptar
        </h2>
        <ul className="mt-4 grid gap-x-8 gap-y-4 sm:grid-cols-2">
          {ANTES_DE_ACEPTAR.map((t) => (
            <li key={t} className="border-t-2 border-tinta pt-3 text-pretty">
              {t}
            </li>
          ))}
        </ul>
        <p className="mt-8 text-pretty">
          ¿No te cierra?{" "}
          <Link href="/mensaje?para=refinanciar" className="font-semibold text-tinta underline underline-offset-4">
            Pediles otra propuesta por escrito
          </Link>
          .
        </p>
      </section>
      <p className="mt-10 text-sm text-grafito-suave">
        Calculamos con cuotas fijas, una por mes, y la primera dentro de un mes. Si las cuotas suben o hay gastos aparte,
        el costo es mayor. No descontamos la inflación: con el tiempo, una cuota fija en pesos pesa menos.
      </p>
    </section>
  );
}

function Comparacion({ ofertas }: { ofertas: Calculo["ofertas"] }) {
  const totales = ofertas.map((o) => o.totalCentavos);
  const cuotas = ofertas.map((o) => o.valorCentavos);
  const barata = totales.indexOf(Math.min(...totales));
  const liviana = cuotas.indexOf(Math.min(...cuotas));
  const diferencia = Math.max(...totales) - totales[barata];
  return (
    <p className="mb-5 rounded-3xl bg-tinta p-6 text-xl font-semibold text-pretty text-white cifras sm:p-8">
      {diferencia === 0
        ? "Las ofertas cuestan lo mismo en total."
        : `La oferta ${LETRAS[barata]} es la que menos cuesta: pagás ${ofertas.length > 2 ? "hasta " : ""}${pesos(diferencia)} menos en total.`}
      {diferencia > 0 && cuotas[liviana] < cuotas[barata]
        ? ` La ${LETRAS[liviana]} tiene la cuota más baja, pero la terminás pagando más cara.`
        : ""}
    </p>
  );
}

function Tarjeta({ o, deuda, nombre }: { o: Calculo["ofertas"][number]; deuda: number; nombre?: string }) {
  const interes = o.diferenciaCentavos;
  const titulo =
    interes > 0
      ? `Pagás ${pesos(interes)} de más.`
      : interes === 0
        ? "Pagás lo mismo que debés, sin interés."
        : `Pagás ${pesos(-interes)} menos de lo que debés.`;
  return (
    <article className="overflow-hidden rounded-3xl bg-superficie shadow-elevada">
      <div className="p-6 sm:p-9">
        {nombre ? <p className="font-semibold text-grafito-suave">{nombre}</p> : null}
        <h2 className="text-[1.9rem] leading-[1.1] font-bold tracking-[-0.02em] cifras sm:text-[2.5rem]">{titulo}</h2>
        <p className="mt-3 text-lg text-pretty cifras">
          Debés {pesos(deuda)} y terminás pagando {pesos(o.totalCentavos)}.
          {interes < 0 ? " Eso es una quita: pedí que la confirmen por escrito antes de pagar." : ""}
        </p>
        {interes > 0 ? (
          <>
            <Cuotas total={o.cuotas} cubren={o.cuotasCubrenDeuda} />
            <div className="mt-7 border-t border-linea pt-5">
              <p className="text-pretty">
                Es como un préstamo con un CFT de{" "}
                <strong className="text-tinta cifras">{porcentaje(o.tea)} anual</strong>.
              </p>
              <p className="mt-1 text-[0.95rem] text-pretty text-grafito-suave">
                El CFT es el costo de todo junto. Comparalo con el que figura en tu resumen o con el de otro préstamo: el
                más bajo es el más barato.
              </p>
            </div>
          </>
        ) : null}
      </div>
    </article>
  );
}

/**
 * Una pieza por cuota: en tinta las que devuelven la deuda, en naranja las que
 * son puro interés. Muestra un porcentaje que nadie entiende como algo que se
 * puede contar.
 */
function Cuotas({ total, cubren }: { total: number; cubren: number }) {
  const interes = total - cubren;
  return (
    <figure className="mt-7">
      <figcaption className="text-pretty">
        {interes > 0 ? (
          <>
            Con la cuota <strong className="text-tinta">{cubren}</strong> ya devolviste todo lo que debías.{" "}
            {interes === 1 ? "La última es" : `Las otras ${interes} son`} interés.
          </>
        ) : (
          "El interés está repartido y entra en la última cuota."
        )}
      </figcaption>
      <div aria-hidden className={total <= 72 ? "mt-3 flex flex-wrap gap-1" : "mt-3 flex h-7 gap-1"}>
        {total <= 72 ? (
          Array.from({ length: total }, (_, i) => (
            <span
              key={i}
              className={`h-7 w-[calc((100%-2.75rem)/12)] rounded-md sm:w-9 ${i < cubren ? "bg-tinta" : "bg-sit-problemas"}`}
            />
          ))
        ) : (
          <>
            <span className="rounded-l-lg bg-tinta" style={{ flexGrow: cubren }} />
            <span className="rounded-r-lg bg-sit-problemas" style={{ flexGrow: interes }} />
          </>
        )}
      </div>
      <p aria-hidden className="mt-2 flex gap-4 text-sm text-grafito-suave">
        <span className="flex items-center gap-1.5">
          <span className="size-2.5 rounded-full bg-tinta" />
          {plural(cubren, "cuota", "cuotas")} de deuda
        </span>
        {interes > 0 ? (
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-full bg-sit-problemas" />
            {interes} de interés
          </span>
        ) : null}
      </p>
    </figure>
  );
}
