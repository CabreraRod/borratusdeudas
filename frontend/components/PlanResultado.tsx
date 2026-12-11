"use client";

import { useState } from "react";
import type { Plan, RespuestaPlan } from "@/lib/api";
import { mesDelPlan, pesos, plural } from "@/lib/pesos";
import { DESPUES_DE_PAGAR } from "@/lib/textos";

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

  return (
    <section className="mt-12 border-t-4 border-marca pt-8" aria-labelledby="tu-plan">
      <h2 id="tu-plan" className="text-[1.9rem] leading-tight font-bold text-balance">
        Pagando {pesos(presupuesto)} por mes, terminás en {mesDelPlan(a.meses)}.
      </h2>
      <p className="mt-3 text-lg text-pretty cifras">
        Son {duracion(a.meses)}. En total pagás {pesos(a.pagadoTotalCentavos)}, de los cuales{" "}
        {pesos(a.interesesTotalesCentavos)} son intereses.
      </p>

      <div className="mt-6 rounded-2xl bg-marca-clara p-5">
        <h3 className="font-bold text-lg">Empezá por la deuda más cara</h3>
        <p className="mt-1 max-w-prose text-pretty">
          Pagá siempre el mínimo de todas y poné lo que te sobra en{" "}
          <strong>{orden(a)[0]?.id}</strong>, que es la que más intereses te cobra. Cuando la termines, pasá ese
          dinero a la siguiente.
          {b && ahorro > 100
            ? ` Así ahorrás ${pesos(ahorro)} en intereses comparado con empezar por la más chica.`
            : b
              ? " En tu caso, empezar por la más chica cuesta casi lo mismo: si te motiva más, también sirve."
              : ""}
        </p>
      </div>

      <Comparacion a={a} b={b} />
      <Cronograma plan={a} />

      <section className="mt-10" aria-labelledby="despues">
        <h3 id="despues" className="text-xl font-bold">
          Qué pasa después de pagar
        </h3>
        <dl className="mt-3 space-y-4">
          {DESPUES_DE_PAGAR.map((d) => (
            <div key={d.titulo}>
              <dt className="font-bold">{d.titulo}</dt>
              <dd className="max-w-prose text-pretty text-tinta-suave">{d.texto}</dd>
            </div>
          ))}
        </dl>
      </section>

      <p className="mt-8 text-sm text-tinta-suave">
        Es una estimación con las tasas que cargaste, suponiendo que no sumás deudas nuevas. Los bancos pueden calcular
        el interés de otra forma y cambiar las tasas.
      </p>
    </section>
  );
}

function Comparacion({ a, b }: { a: Plan; b: Plan | null }) {
  const col = (p: Plan | null, nombre: string, explicacion: string, destacada: boolean) => (
    <div className={`rounded-2xl border-2 p-4 ${destacada ? "border-marca bg-superficie" : "border-linea"}`}>
      <h4 className="font-bold text-lg">{nombre}</h4>
      <p className="text-sm text-tinta-suave">{explicacion}</p>
      {p ? (
        <dl className="mt-3 space-y-2 cifras">
          <div>
            <dt className="text-sm text-tinta-suave">Terminás en</dt>
            <dd className="font-bold">{mesDelPlan(p.meses)}</dd>
          </div>
          <div>
            <dt className="text-sm text-tinta-suave">Intereses</dt>
            <dd className="font-bold">{pesos(p.interesesTotalesCentavos)}</dd>
          </div>
          <div>
            <dt className="text-sm text-tinta-suave">Orden</dt>
            <dd>
              <ol className="list-decimal pl-5">
                {orden(p).map((d) => (
                  <li key={d.id}>{d.id}</li>
                ))}
              </ol>
            </dd>
          </div>
        </dl>
      ) : (
        <p className="mt-3 font-bold">
          Con este presupuesto no terminás nunca: mientras pagás la más chica, los intereses de la más cara crecen más
          rápido de lo que pagás.
        </p>
      )}
    </div>
  );
  return (
    <section className="mt-8" aria-labelledby="comparar">
      <h3 id="comparar" className="text-xl font-bold">
        Las dos formas de ordenar los pagos
      </h3>
      <div className="mt-3 grid gap-3 sm:grid-cols-2">
        {col(a, "La más cara primero", "También se llama «avalancha». Es la que menos intereses paga.", true)}
        {col(b, "La más chica primero", "También se llama «bola de nieve». Cancelás deudas antes y eso motiva.", false)}
      </div>
    </section>
  );
}

function Cronograma({ plan }: { plan: Plan }) {
  const [todos, setTodos] = useState(false);
  const meses = todos ? plan.cronograma : plan.cronograma.slice(0, 12);
  return (
    <section className="mt-10" aria-labelledby="mes-a-mes">
      <h3 id="mes-a-mes" className="text-xl font-bold">
        Mes a mes
      </h3>
      <p className="text-tinta-suave">Cuánto pagarle a cada una, empezando por la más cara.</p>
      <ol className="mt-3 divide-y divide-linea border-y border-linea">
        {meses.map((m) => {
          const resta = m.pagos.reduce((s, p) => s + p.saldoCentavos, 0);
          return (
            <li key={m.mes} className="py-3">
              <p className="font-bold first-letter:uppercase">{mesDelPlan(m.mes)}</p>
              <ul className="mt-1 space-y-0.5 cifras">
                {m.pagos
                  .filter((p) => p.pagoCentavos > 0)
                  .map((p) => (
                    <li key={p.id} className="flex justify-between gap-4">
                      <span>
                        {p.id}
                        {p.saldoCentavos === 0 ? <strong className="ml-2 text-marca-oscura">¡terminada!</strong> : null}
                      </span>
                      <span>{pesos(p.pagoCentavos)}</span>
                    </li>
                  ))}
              </ul>
              <p className="mt-1 text-sm text-tinta-suave cifras">
                {resta > 0 ? `Te quedan ${pesos(resta)}` : "Deuda cero"}
              </p>
            </li>
          );
        })}
      </ol>
      {plan.cronograma.length > 12 ? (
        <button
          type="button"
          onClick={() => setTodos((t) => !t)}
          className="mt-3 underline underline-offset-4 text-marca-oscura"
        >
          {todos ? "Ver solo el primer año" : `Ver los ${plan.cronograma.length} meses`}
        </button>
      ) : null}
    </section>
  );
}
