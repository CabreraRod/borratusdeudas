"use client";

import { useState } from "react";
import type { Plan, RespuestaPlan } from "@/lib/api";
import { mesDelPlan, pesos, plural } from "@/lib/pesos";
import { DESPUES_DE_PAGAR } from "@/lib/textos";
import { IconoBandera } from "./Iconos";

type Props = { r: RespuestaPlan; nombres: string[]; presupuesto: number };

function duracion(meses: number) {
  if (meses < 12) return plural(meses, "mes", "meses");
  const a = Math.floor(meses / 12);
  const m = meses % 12;
  return `${plural(a, "año", "años")}${m ? ` y ${plural(m, "mes", "meses")}` : ""}`;
}

/** Orden en que se termina cada deuda. */
function orden(p: Plan) {
  return [...p.deudas].sort((a, b) => a.mesSaldada - b.mesSaldada);
}

export function PlanResultado({ r, presupuesto }: Props) {
  const a = r.avalancha;
  const b = r.bolaDeNieve;
  const ahorro = r.ahorroInteresesCentavos ?? 0;
  // La que recibe lo que sobra: la de tasa más alta, no la que se termina antes.
  // Puede faltar unos minutos en un deploy: el front se publica antes que la API.
  const prioridad = a.prioridad ?? [];
  const primera = prioridad[0];
  const varias = prioridad.length > 1;
  // A dónde pasa ese dinero después: la próxima que siga abierta. Una más
  // barata puede haberse terminado antes, con solo pagar el mínimo.
  const mesDe = (id: string) => a.deudas.find((d) => d.id === id)?.mesSaldada ?? 0;
  const siguiente = prioridad.slice(1).find((id) => mesDe(id) > mesDe(primera));
  const capital = a.pagadoTotalCentavos - a.interesesTotalesCentavos;

  return (
    <section className="mt-14" aria-labelledby="tu-plan">
      {/* El resultado: cuándo terminás, y el camino hasta ahí. */}
      <div className="overflow-hidden rounded-3xl bg-superficie shadow-elevada">
        <div className="bg-tinta p-6 text-white sm:p-9">
          <p className="font-medium text-white/80 cifras">Pagando {pesos(presupuesto)} por mes</p>
          <h2 id="tu-plan" className="mt-1 text-[2.1rem] leading-[1.08] font-bold tracking-[-0.02em] text-white sm:text-5xl">
            Terminás en {mesDelPlan(a.meses)}.
          </h2>
          <p className="mt-3 text-lg text-white/90">Son {duracion(a.meses)}.</p>
        </div>

        <div className="p-6 sm:p-9">
          <dl className="grid grid-cols-2 gap-4 sm:max-w-lg">
            <div>
              <dt className="text-sm text-grafito-suave">En total pagás</dt>
              <dd className="text-xl font-bold text-tinta cifras">{pesos(a.pagadoTotalCentavos)}</dd>
            </div>
            <div>
              <dt className="text-sm text-grafito-suave">De eso, intereses</dt>
              <dd className="text-xl font-bold text-tinta cifras">{pesos(a.interesesTotalesCentavos)}</dd>
            </div>
          </dl>
          {/* Cuánto de lo que pagás es deuda y cuánto es interés. */}
          <div aria-hidden className="mt-3 flex h-2.5 overflow-hidden rounded-full bg-linea sm:max-w-lg">
            <div className="bg-tinta" style={{ width: `${(capital / Math.max(1, a.pagadoTotalCentavos)) * 100}%` }} />
            <div className="bg-sit-problemas" style={{ flex: 1 }} />
          </div>
          <p aria-hidden className="mt-1.5 flex gap-4 text-sm text-grafito-suave">
            <span className="flex items-center gap-1.5">
              <span className="size-2.5 rounded-full bg-tinta" />
              Deuda
            </span>
            <span className="flex items-center gap-1.5">
              <span className="size-2.5 rounded-full bg-sit-problemas" />
              Intereses
            </span>
          </p>

          <Camino plan={a} />
        </div>
      </div>

      <div className="mt-5 rounded-3xl bg-sit-ok-claro p-6 sm:p-8">
        <h3 className="text-xl font-bold">
          {varias ? "Poné lo que te sobra en la más cara" : "Pagá siempre lo mismo, sin bajar"}
        </h3>
        <p className="mt-2 max-w-prose text-pretty">
          {varias ? (
            <>
              Pagá siempre el mínimo de todas y poné lo que te sobra en <strong className="text-tinta">{primera}</strong>,
              que es la que más intereses te cobra.
              {siguiente ? (
                <>
                  {" "}
                  Cuando la termines, pasá ese dinero a <strong className="text-tinta">{siguiente}</strong>.
                </>
              ) : (
                " Cuando termines las otras, sumale también lo que les pagabas."
              )}
            </>
          ) : (
            "Aunque el mínimo baje mes a mes, seguí pagando el mismo monto: así terminás antes y pagás menos intereses."
          )}
          {varias && b && ahorro > 100
            ? ` Así ahorrás ${pesos(ahorro)} en intereses comparado con empezar por la más chica.`
            : varias && b
              ? " En tu caso, empezar por la más chica cuesta casi lo mismo: si te motiva más, también sirve."
              : ""}
        </p>
      </div>

      <button
        type="button"
        onClick={() => window.print()}
        className="presionable mt-5 min-h-12 w-full rounded-2xl border-2 border-tinta px-5 font-semibold text-tinta hover:bg-tinta-clara print:hidden"
      >
        Imprimir o guardar en PDF
      </button>
      <p className="mt-2 text-center text-sm text-grafito-suave print:hidden">
        No guardamos tu plan: si cerrás la página, se borra.
      </p>

      {varias ? <Comparacion a={a} b={b} /> : null}
      <Cronograma plan={a} />

      <section className="mt-14" aria-labelledby="despues">
        <h3 id="despues" className="text-2xl font-bold">
          Qué pasa después de pagar
        </h3>
        <dl className="mt-5 grid gap-x-8 gap-y-6 sm:grid-cols-2">
          {DESPUES_DE_PAGAR.map((d) => (
            <div key={d.titulo} className="border-t-2 border-tinta pt-3">
              <dt className="font-bold text-tinta">{d.titulo}</dt>
              <dd className="mt-1 text-pretty text-grafito-suave">{d.texto}</dd>
            </div>
          ))}
        </dl>
      </section>

      <p className="mt-10 text-sm text-grafito-suave">
        Es una estimación con las tasas que cargaste, suponiendo que no sumás deudas nuevas. Los bancos pueden calcular
        el interés de otra forma y cambiar las tasas.
      </p>
    </section>
  );
}

/**
 * El camino a deuda cero: una barra por deuda, desde hoy hasta el mes en que
 * la terminás. Se ve cómo caen una atrás de otra hasta la bandera.
 */
function Camino({ plan }: { plan: Plan }) {
  const total = Math.max(1, plan.meses);
  const deudas = orden(plan);
  return (
    <figure className="mt-9">
      <figcaption className="font-bold text-tinta">Tu camino a deuda cero</figcaption>
      <ol className="mt-4 space-y-3.5">
        {deudas.map((d, i) => (
          <li key={d.id}>
            <div className="flex flex-col text-[0.95rem] sm:flex-row sm:items-baseline sm:justify-between sm:gap-3">
              <span className="min-w-0 font-semibold text-grafito">{d.id}</span>
              <span className="text-sm text-grafito-suave sm:shrink-0 sm:text-[0.95rem]">
                terminás en <span className="font-medium text-tinta">{mesDelPlan(d.mesSaldada)}</span>
              </span>
            </div>
            <div aria-hidden className="relative mt-1.5 h-3 rounded-full bg-fondo">
              <div
                className="semaforo-tramo absolute inset-y-0 left-0 rounded-full bg-tinta"
                style={{ width: `${(d.mesSaldada / total) * 100}%`, animationDelay: `${i * 90}ms` }}
              />
              <span
                className="semaforo-tramo absolute top-1/2 size-4 -translate-x-1/2 -translate-y-1/2 rounded-full border-[3px] border-superficie bg-sit-ok"
                style={{ left: `${(d.mesSaldada / total) * 100}%`, animationDelay: `${i * 90 + 200}ms` }}
              />
            </div>
          </li>
        ))}
      </ol>
      <div aria-hidden className="mt-3 flex justify-between text-sm text-grafito-suave">
        <span>Hoy</span>
        <span className="flex items-center gap-1 font-semibold text-sit-ok-tinta">
          <IconoBandera className="size-4" />
          Deuda cero
        </span>
      </div>
    </figure>
  );
}

function Comparacion({ a, b }: { a: Plan; b: Plan | null }) {
  const col = (p: Plan | null, nombre: string, explicacion: string, destacada: boolean) => (
    <div
      className={`rounded-2xl p-5 ${destacada ? "bg-superficie shadow-[0_0_0_2px_var(--color-tinta)]" : "bg-superficie shadow-tarjeta"}`}
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h4 className="text-lg font-bold">{nombre}</h4>
        {destacada ? (
          <span className="rounded-full bg-tinta px-2.5 py-0.5 text-xs font-semibold text-white">Recomendada</span>
        ) : null}
      </div>
      <p className="mt-0.5 text-sm text-pretty text-grafito-suave">{explicacion}</p>
      {p ? (
        <dl className="mt-4 space-y-3 cifras">
          <div className="flex justify-between gap-3">
            <dt className="text-grafito-suave">Terminás en</dt>
            <dd className="font-semibold text-tinta">{mesDelPlan(p.meses)}</dd>
          </div>
          <div className="flex justify-between gap-3">
            <dt className="text-grafito-suave">Intereses</dt>
            <dd className="font-semibold text-tinta">{pesos(p.interesesTotalesCentavos)}</dd>
          </div>
          <div>
            <dt className="text-grafito-suave">A cuál va lo que sobra</dt>
            <dd>
              <ol className="mt-1 list-decimal space-y-0.5 pl-5 marker:text-grafito-suave">
                {p.prioridad?.map((id) => (
                  <li key={id}>{id}</li>
                ))}
              </ol>
            </dd>
          </div>
        </dl>
      ) : (
        <p className="mt-4 font-semibold text-sit-alto-tinta">
          Con este presupuesto no terminás nunca: mientras pagás la más chica, los intereses de la más cara crecen más
          rápido de lo que pagás.
        </p>
      )}
    </div>
  );
  return (
    <section className="mt-14" aria-labelledby="comparar">
      <h3 id="comparar" className="text-2xl font-bold">
        Las dos formas de ordenar los pagos
      </h3>
      <div className="mt-5 grid gap-4 sm:grid-cols-2">
        {col(a, "La más cara primero", "También se llama «avalancha». Es la que menos intereses paga.", true)}
        {col(b, "La más chica primero", "También se llama «bola de nieve». Cancelás deudas antes y eso motiva.", false)}
      </div>
    </section>
  );
}

function Cronograma({ plan }: { plan: Plan }) {
  const [todos, setTodos] = useState(false);
  return (
    <section className="mt-14" aria-labelledby="mes-a-mes">
      <h3 id="mes-a-mes" className="text-2xl font-bold">
        Mes a mes
      </h3>
      <p className="mt-1 text-grafito-suave">Cuánto pagarle a cada una.</p>
      <ol className="mt-5 divide-y divide-linea overflow-hidden rounded-2xl bg-superficie shadow-tarjeta">
        {plan.cronograma.map((m, i) => {
          const resta = m.pagos.reduce((s, p) => s + p.saldoCentavos, 0);
          return (
            // Al imprimir van todos los meses, aunque en pantalla se vea solo el primer año.
            <li
              key={m.mes}
              className={`${todos || i < 12 ? "grid" : "hidden print:grid"} break-inside-avoid gap-x-6 gap-y-1 px-5 py-4 sm:grid-cols-[11.5rem_1fr] sm:px-6`}
            >
              <div>
                <p className="font-bold text-tinta first-letter:uppercase">{mesDelPlan(m.mes)}</p>
                <p className="text-sm text-grafito-suave cifras">
                  {resta > 0 ? `Te quedan ${pesos(resta)}` : "Deuda cero"}
                </p>
              </div>
              <ul className="space-y-0.5 cifras">
                {m.pagos
                  .filter((p) => p.pagoCentavos > 0)
                  .map((p) => (
                    <li key={p.id} className="flex justify-between gap-4">
                      <span className="min-w-0">
                        {p.id}
                        {p.saldoCentavos === 0 ? (
                          <strong className="ml-2 rounded-full bg-sit-ok-claro px-2 py-0.5 text-xs text-sit-ok-tinta">
                            ¡terminada!
                          </strong>
                        ) : null}
                      </span>
                      <span className="font-medium text-tinta">{pesos(p.pagoCentavos)}</span>
                    </li>
                  ))}
              </ul>
            </li>
          );
        })}
      </ol>
      {plan.cronograma.length > 12 ? (
        <button
          type="button"
          onClick={() => setTodos((t) => !t)}
          className="mt-3 min-h-11 font-semibold text-tinta underline underline-offset-4 print:hidden"
        >
          {todos ? "Ver solo el primer año" : `Ver los ${plan.cronograma.length} meses`}
        </button>
      ) : null}
    </section>
  );
}
