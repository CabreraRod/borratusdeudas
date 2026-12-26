"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useState } from "react";
import type { Entidad } from "@/lib/api";
import { useDeudaElegida } from "@/lib/deudaElegida";
import { armarMensaje, esObjetivo, MENSAJES, type Objetivo, OBJETIVOS, sumarHabiles } from "@/lib/mensajes";
import { nombreLegible } from "@/lib/nombres";
import { fechaLarga, leerPesos, pesos } from "@/lib/pesos";
import { Campo } from "./Campo";
import { IconoAviso } from "./Iconos";

const OTRA = "otra";

export function MensajeForm() {
  const { entidades, indice } = useDeudaElegida();
  const para = useSearchParams().get("para");
  return (
    <Formulario
      key={`${para}-${indice}-${entidades.length}`}
      entidades={entidades}
      indice={indice}
      objetivoInicial={esObjetivo(para) ? para : "refinanciar"}
    />
  );
}

/**
 * El formulario en blanco, para el HTML estático: lo elegido viene en la URL y
 * recién se conoce en el navegador. Sin esto la página llega vacía y salta al
 * cargar. Va sin la fecha límite, que sería la del día del build.
 */
export function MensajeFormInicial() {
  return <Formulario entidades={[]} indice={-1} objetivoInicial="refinanciar" sinFecha />;
}

function Formulario({
  entidades,
  indice,
  objetivoInicial,
  sinFecha = false,
}: {
  entidades: Entidad[];
  indice: number;
  objetivoInicial: Objetivo;
  sinFecha?: boolean;
}) {
  const [objetivo, setObjetivo] = useState(objetivoInicial);
  const [elegida, setElegida] = useState(entidades.length === 0 ? OTRA : String(Math.max(0, indice)));
  const [otra, setOtra] = useState("");
  const [monto, setMonto] = useState("");
  // Lo que la persona corrigió a mano. Se descarta si cambia algo de arriba.
  const [editado, setEditado] = useState<string | null>(null);
  const [copiado, setCopiado] = useState<"si" | "no" | null>(null);

  const tipo = MENSAJES[objetivo];
  const entidad = (elegida === OTRA ? otra.trim() : nombreLegible(entidades[Number(elegida)].nombre)) || "[la entidad]";
  const leido = leerPesos(monto);
  const montoMal = monto.trim() !== "" && leido === null;
  const texto =
    editado ?? armarMensaje(objetivo, { entidad, monto: leido ? pesos(Math.round(Number(leido) * 100)) : undefined });

  function cambio(f: () => void) {
    f();
    setEditado(null);
    setCopiado(null);
  }

  async function copiar() {
    try {
      await navigator.clipboard.writeText(texto);
      setCopiado("si");
    } catch {
      setCopiado("no");
    }
  }

  return (
    <>
      <fieldset className="mt-8">
        <legend className="text-xl font-bold text-tinta">¿Qué necesitás?</legend>
        <div className="mt-3 divide-y divide-linea overflow-hidden rounded-2xl bg-superficie shadow-tarjeta">
          {OBJETIVOS.map((o) => (
            <label
              key={o}
              className="flex cursor-pointer gap-3.5 px-5 py-3.5 transition-colors hover:bg-fondo has-checked:bg-tinta-clara has-focus-visible:outline-3 has-focus-visible:-outline-offset-3 has-focus-visible:outline-tinta"
            >
              <input
                type="radio"
                name="objetivo"
                value={o}
                checked={o === objetivo}
                onChange={() => cambio(() => setObjetivo(o))}
                className="mt-1 size-5 shrink-0 accent-tinta outline-none"
              />
              <span>
                <span className="block font-semibold text-tinta">{MENSAJES[o].titulo}</span>
                <span className="block text-[0.95rem] text-pretty text-grafito-suave">{MENSAJES[o].ayuda}</span>
              </span>
            </label>
          ))}
        </div>
      </fieldset>

      <div className="mt-6 grid items-start gap-4 sm:grid-cols-2">
        {entidades.length > 0 ? (
          <div>
            <label htmlFor="entidad" className="block font-semibold text-tinta">
              ¿A quién le escribís?
            </label>
            <p className="text-sm text-grafito-suave">Las que figuran en tu consulta.</p>
            <select
              id="entidad"
              value={elegida}
              onChange={(e) => cambio(() => setElegida(e.target.value))}
              className="mt-1.5 min-h-[3.25rem] w-full rounded-xl border-2 border-linea bg-superficie px-3 text-lg text-tinta focus:border-tinta focus:outline-none"
            >
              {entidades.map((e, i) => (
                <option key={i} value={i}>
                  {nombreLegible(e.nombre)}
                </option>
              ))}
              <option value={OTRA}>Otra entidad</option>
            </select>
          </div>
        ) : null}
        {elegida === OTRA ? (
          <Campo
            id="otra"
            etiqueta={entidades.length > 0 ? "¿Cuál?" : "¿A quién le escribís?"}
            ayuda="El banco, la tarjeta o la financiera."
            valor={otra}
            onChange={(v) => cambio(() => setOtra(v))}
            texto
          />
        ) : null}
        {tipo.pideMonto ? (
          <Campo
            id="monto"
            etiqueta={tipo.pideMonto.etiqueta}
            ayuda={tipo.pideMonto.ayuda}
            valor={monto}
            error={montoMal ? "Escribilo con números, por ejemplo 80.000." : undefined}
            onChange={(v) => cambio(() => setMonto(v))}
            prefijo="$"
          />
        ) : null}
      </div>

      {tipo.reconoce ? (
        <p className="mt-6 flex gap-3 rounded-2xl border border-aviso-borde bg-aviso p-4 text-[0.95rem] text-pretty">
          <IconoAviso className="mt-0.5 size-5 shrink-0 text-sit-leve-tinta" />
          <span>
            <strong>Si hace años que no pagás esta deuda, consultá antes de mandarlo.</strong> Las deudas dejan de poder
            reclamarse en la Justicia después de un tiempo (en general 5 años, y 3 para tarjetas de crédito), y reconocer
            que debés puede hacer que ese plazo empiece de cero. Te puede orientar un abogado o Defensa del Consumidor.
          </span>
        </p>
      ) : null}

      <section aria-labelledby="tu-mensaje" className="mt-6 overflow-hidden rounded-3xl bg-superficie shadow-elevada">
        <div className="p-6 sm:p-8">
          <h2 id="tu-mensaje" className="text-xl font-bold">
            Tu mensaje
          </h2>
          <p id="mensaje-ayuda" className="mt-0.5 text-[0.95rem] text-grafito-suave">
            Completá lo que está entre [corchetes]. Podés cambiar lo que quieras.
          </p>
          <textarea
            aria-labelledby="tu-mensaje"
            aria-describedby="mensaje-ayuda"
            value={texto}
            onChange={(e) => {
              setEditado(e.target.value);
              setCopiado(null);
            }}
            className="mt-4 field-sizing-content min-h-80 w-full resize-y rounded-2xl border-2 border-linea bg-fondo p-4 leading-relaxed focus:border-tinta focus:bg-superficie focus:outline-none"
          />
          <button
            type="button"
            onClick={copiar}
            className="presionable mt-4 min-h-14 w-full rounded-2xl bg-tinta px-6 text-lg font-semibold text-white hover:bg-tinta-hover"
          >
            Copiar el mensaje
          </button>
          <p role="status" className="mt-3 text-center font-semibold empty:hidden">
            {copiado === "si" ? (
              <span className="text-sit-ok-tinta">Copiado. Pegalo donde se lo vayas a mandar.</span>
            ) : copiado === "no" ? (
              "No pudimos copiarlo. Mantené apretado el texto y elegí «Copiar»."
            ) : null}
          </p>
        </div>
      </section>

      <Despues objetivo={objetivo} sinFecha={sinFecha} />
    </>
  );
}

function Despues({ objetivo, sinFecha }: { objetivo: Objetivo; sinFecha: boolean }) {
  const tipo = MENSAJES[objetivo];
  return (
    <section className="mt-12" aria-labelledby="despues">
      <h2 id="despues" className="text-2xl font-bold">
        Después de mandarlo
      </h2>
      <ul className="mt-4 list-disc space-y-2 pl-5 text-pretty marker:text-tinta">
        {tipo.despues.map((t) => (
          <li key={t}>{t}</li>
        ))}
      </ul>
      {objetivo === "refinanciar" ? (
        <Link href="/oferta" className="mt-4 inline-block font-semibold text-tinta underline underline-offset-4">
          Ver si me conviene una oferta
        </Link>
      ) : null}
      <div className="mt-8 border-t-2 border-tinta pt-4">
        <h3 className="text-lg font-bold">Si no te responden</h3>
        <p className="mt-1 max-w-prose text-pretty">
          Tienen 10 días hábiles. Si lo mandás hoy, vencen{" "}
          {sinFecha ? (
            "en unas dos semanas"
          ) : (
            <>
              alrededor del <strong className="text-tinta">{fechaLarga(sumarHabiles(new Date(), 10))}</strong>
            </>
          )}{" "}
          (más, si hay feriados). Pasado
          ese plazo, o si la respuesta no te sirve, podés reclamar gratis ante el BCRA con tu número de reclamo.
        </p>
        <a
          href={tipo.reclamo.url}
          target="_blank"
          rel="noreferrer"
          className="mt-3 inline-block font-semibold text-tinta underline underline-offset-4"
        >
          {tipo.reclamo.texto} (se abre en su web)
        </a>
      </div>
    </section>
  );
}
