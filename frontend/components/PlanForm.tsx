"use client";

import { useId, useRef, useState } from "react";
import { calcularPlan, ErrorApi, type RespuestaPlan, type TipoTasa } from "@/lib/api";
import { nombreLegible } from "@/lib/nombres";
import { leerPesos, leerTasa, pesos } from "@/lib/pesos";
import { useResultado } from "@/lib/sesion";
import { AYUDA_TASA } from "@/lib/textos";
import { AvisoDemora, useDespertarServidor } from "./AvisoDemora";
import { PlanResultado } from "./PlanResultado";

type Fila = { clave: number; nombre: string; saldo: string; minimo: string; tasa: string; tipo: TipoTasa };
type Errores = Record<string, string>;

let proxima = 1;
const filaVacia = (): Fila => ({ clave: proxima++, nombre: "", saldo: "", minimo: "", tasa: "", tipo: "CFT" });

function sinClave(e: Errores, clave: string): Errores {
  if (!(clave in e)) return e;
  const copia = { ...e };
  delete copia[clave];
  return copia;
}

/** "1483000" en centavos → "1.483.000" para precargar el campo. */
function aCampo(centavos: number) {
  return pesos(centavos).replace(/^\$\s*/, "").replace(/ /g, "");
}

export function PlanForm() {
  const resultado = useResultado();
  const [filas, setFilas] = useState<Fila[]>(() => [filaVacia()]);
  const [presupuesto, setPresupuesto] = useState("");
  const [errores, setErrores] = useState<Errores>({});
  const [errorGeneral, setErrorGeneral] = useState<{ texto: string; minimo?: number } | null>(null);
  const [plan, setPlan] = useState<{ r: RespuestaPlan; nombres: string[]; presupuesto: number } | null>(null);
  const [cargando, setCargando] = useState(false);
  const resultadoRef = useRef<HTMLDivElement>(null);
  useDespertarServidor();

  const delBCRA = resultado?.entidades ?? [];

  function precargar() {
    setFilas(
      delBCRA.slice(0, 12).map((e) => ({
        ...filaVacia(),
        nombre: nombreLegible(e.nombre),
        saldo: aCampo(e.montoCentavos),
      })),
    );
    setPlan(null);
  }

  function cambiar(clave: number, campo: keyof Fila, valor: string) {
    setFilas((fs) => fs.map((f) => (f.clave === clave ? { ...f, [campo]: valor } : f)));
    setErrores((e) => sinClave(e, `${clave}.${campo}`));
  }

  async function calcular(ev: React.FormEvent) {
    ev.preventDefault();
    setErrorGeneral(null);
    const errs: Errores = {};
    const usados = new Map<string, number>();
    const deudas = filas.map((f, i) => {
      const saldo = leerPesos(f.saldo);
      const minimo = f.minimo.trim() === "" ? "0" : leerPesos(f.minimo);
      const tasa = leerTasa(f.tasa);
      if (!saldo || saldo === "0") errs[`${f.clave}.saldo`] = "Poné cuánto debés, por ejemplo 150.000.";
      if (minimo === null) errs[`${f.clave}.minimo`] = "Escribilo con números, por ejemplo 15.000.";
      if (tasa === null) errs[`${f.clave}.tasa`] = "Poné el porcentaje, por ejemplo 120 o 85,5.";
      // El id tiene que ser único: lo usa la API para devolver cada deuda.
      const base = f.nombre.trim() || `Deuda ${i + 1}`;
      const n = (usados.get(base) ?? 0) + 1;
      usados.set(base, n);
      return {
        id: n === 1 ? base : `${base} (${n})`,
        saldo: saldo ?? "",
        pagoMinimo: minimo ?? "",
        tasa: tasa ?? "",
        tipoTasa: f.tipo,
      };
    });
    const pres = leerPesos(presupuesto);
    if (!pres || pres === "0") errs.presupuesto = "Poné cuánto podés pagar por mes en total.";
    setErrores(errs);
    if (Object.keys(errs).length > 0) {
      setErrorGeneral({ texto: "Revisá los datos marcados en rojo." });
      return;
    }

    setCargando(true);
    try {
      const r = await calcularPlan({ presupuesto: pres!, deudas });
      setPlan({ r, nombres: deudas.map((d) => d.id), presupuesto: Math.round(Number(pres) * 100) });
      requestAnimationFrame(() => resultadoRef.current?.focus());
    } catch (err) {
      setPlan(null);
      if (err instanceof ErrorApi && err.codigo === "presupuesto_insuficiente" && err.presupuestoMinimoCentavos) {
        setErrorGeneral({
          texto: `Con ${pesos(Math.round(Number(pres) * 100))} por mes no llegás a cubrir los pagos mínimos y los intereses: la deuda no bajaría. Necesitás al menos ${pesos(err.presupuestoMinimoCentavos)} por mes.`,
          minimo: err.presupuestoMinimoCentavos,
        });
      } else if (err instanceof ErrorApi) {
        setErrorGeneral({ texto: err.message });
      } else {
        setErrorGeneral({ texto: "Algo salió mal. Probá de nuevo." });
      }
    } finally {
      setCargando(false);
    }
  }

  return (
    <>
      <form onSubmit={calcular} noValidate className="mt-8">
        {delBCRA.length > 0 ? (
          <div className="mb-6 rounded-xl border border-linea bg-superficie p-4">
            <p>
              Podés empezar con las {delBCRA.length === 1 ? "deuda" : `${delBCRA.length} deudas`} que informó el BCRA y
              corregir los montos con tu último resumen.
            </p>
            <button
              type="button"
              onClick={precargar}
              className="mt-3 rounded-lg border-2 border-marca px-4 py-2 font-bold text-marca-oscura"
            >
              Usar mis deudas del BCRA
            </button>
          </div>
        ) : null}

        <ol className="space-y-5">
          {filas.map((f, i) => (
            <FilaDeuda
              key={f.clave}
              f={f}
              n={i + 1}
              errores={errores}
              cambiar={cambiar}
              quitar={filas.length > 1 ? () => setFilas((fs) => fs.filter((x) => x.clave !== f.clave)) : undefined}
            />
          ))}
        </ol>
        <button
          type="button"
          onClick={() => setFilas((fs) => [...fs, filaVacia()])}
          className="mt-4 rounded-lg border-2 border-dashed border-linea px-4 py-2 font-bold text-tinta-suave hover:border-marca hover:text-marca-oscura"
        >
          Agregar otra deuda
        </button>

        <div className="mt-8 rounded-2xl bg-marca-clara p-5">
          <Campo
            id="presupuesto"
            etiqueta="¿Cuánto podés pagar por mes, en total?"
            ayuda="Sumando todas las deudas. Pensá en un monto que puedas sostener todos los meses."
            valor={presupuesto}
            error={errores.presupuesto}
            onChange={(v) => {
              setPresupuesto(v);
              setErrores((e) => sinClave(e, "presupuesto"));
            }}
            prefijo="$"
            grande
          />
          <button
            type="submit"
            disabled={cargando}
            className="mt-4 w-full rounded-xl bg-marca px-6 py-3 text-lg font-bold text-white hover:bg-marca-oscura disabled:opacity-70 sm:w-auto"
          >
            {cargando ? "Calculando…" : "Calcular mi plan"}
          </button>
          {cargando ? <AvisoDemora /> : null}
          {errorGeneral ? (
            <div role="alert" className="mt-3">
              <p className="font-bold text-error">{errorGeneral.texto}</p>
              {errorGeneral.minimo ? (
                <button
                  type="button"
                  className="mt-2 underline underline-offset-4 text-marca-oscura"
                  onClick={() => {
                    setPresupuesto(aCampo(errorGeneral.minimo!));
                    setErrorGeneral(null);
                  }}
                >
                  Usar {pesos(errorGeneral.minimo)} por mes
                </button>
              ) : null}
            </div>
          ) : null}
        </div>
      </form>

      <div ref={resultadoRef} tabIndex={-1} className="outline-none">
        {plan ? <PlanResultado {...plan} /> : null}
      </div>
    </>
  );
}

function FilaDeuda({
  f,
  n,
  errores,
  cambiar,
  quitar,
}: {
  f: Fila;
  n: number;
  errores: Errores;
  cambiar: (clave: number, campo: keyof Fila, valor: string) => void;
  quitar?: () => void;
}) {
  const id = useId();
  const e = (c: string) => errores[`${f.clave}.${c}`];
  return (
    <li className="rounded-2xl border border-linea bg-superficie p-4 sm:p-5">
      <div className="flex items-start justify-between gap-3">
        <div className="flex-1">
          <label htmlFor={`${id}-nombre`} className="sr-only">
            Nombre de la deuda {n}
          </label>
          <input
            id={`${id}-nombre`}
            value={f.nombre}
            onChange={(ev) => cambiar(f.clave, "nombre", ev.target.value)}
            placeholder={`Deuda ${n}: por ejemplo, tarjeta Visa`}
            maxLength={60}
            className="w-full border-b-2 border-linea bg-transparent pb-1 text-lg font-bold placeholder:font-normal placeholder:text-tinta-suave/60 focus:border-marca focus:outline-none"
          />
        </div>
        {quitar ? (
          <button type="button" onClick={quitar} className="text-sm text-tinta-suave underline underline-offset-4">
            Quitar
          </button>
        ) : null}
      </div>
      <div className="mt-4 grid gap-4 sm:grid-cols-2">
        <Campo
          id={`${id}-saldo`}
          etiqueta="Cuánto debés hoy"
          ayuda="El saldo total de tu último resumen."
          valor={f.saldo}
          error={e("saldo")}
          onChange={(v) => cambiar(f.clave, "saldo", v)}
          prefijo="$"
        />
        <Campo
          id={`${id}-minimo`}
          etiqueta="Pago mínimo por mes"
          ayuda="Si es un préstamo, la cuota. Si no tiene, dejalo vacío."
          valor={f.minimo}
          error={e("minimo")}
          onChange={(v) => cambiar(f.clave, "minimo", v)}
          prefijo="$"
        />
      </div>
      <div className="mt-4">
        <div className="flex items-end gap-2">
          <div className="min-w-0 flex-1">
            <Campo
              id={`${id}-tasa`}
              etiqueta="Tasa de interés anual"
              valor={f.tasa}
              error={e("tasa")}
              onChange={(v) => cambiar(f.clave, "tasa", v)}
              sufijo="%"
            />
          </div>
          <div>
            <label htmlFor={`${id}-tipo`} className="sr-only">
              Tipo de tasa
            </label>
            <select
              id={`${id}-tipo`}
              value={f.tipo}
              onChange={(ev) => cambiar(f.clave, "tipo", ev.target.value)}
              className="rounded-xl border-2 border-linea bg-fondo px-3 py-[0.7rem] font-bold focus:border-marca focus:outline-none"
            >
              <option value="CFT">CFT</option>
              <option value="TNA">TNA</option>
            </select>
          </div>
        </div>
        <details className="mt-2 text-[0.95rem]">
          <summary className="cursor-pointer text-marca-oscura underline underline-offset-4">
            ¿Dónde encuentro la tasa?
          </summary>
          <p className="mt-2 max-w-prose border-l-4 border-linea pl-3">{AYUDA_TASA}</p>
        </details>
      </div>
    </li>
  );
}

function Campo({
  id,
  etiqueta,
  ayuda,
  valor,
  error,
  onChange,
  prefijo,
  sufijo,
  grande,
}: {
  id: string;
  etiqueta: string;
  ayuda?: string;
  valor: string;
  error?: string;
  onChange: (v: string) => void;
  prefijo?: string;
  sufijo?: string;
  grande?: boolean;
}) {
  return (
    <div>
      <label htmlFor={id} className="block font-bold">
        {etiqueta}
      </label>
      {ayuda ? (
        <p id={`${id}-ayuda`} className="text-sm text-tinta-suave">
          {ayuda}
        </p>
      ) : null}
      <div
        className={`mt-1.5 flex items-center rounded-xl border-2 bg-fondo focus-within:border-marca ${
          error ? "border-error" : "border-linea"
        }`}
      >
        {prefijo ? <span className="pl-3 text-tinta-suave">{prefijo}</span> : null}
        <input
          id={id}
          inputMode="decimal"
          autoComplete="off"
          value={valor}
          onChange={(e) => onChange(e.target.value)}
          aria-invalid={error ? true : undefined}
          aria-describedby={[ayuda && `${id}-ayuda`, error && `${id}-error`].filter(Boolean).join(" ") || undefined}
          className={`cifras min-w-0 flex-1 bg-transparent px-2 py-2.5 focus:outline-none ${grande ? "text-2xl" : "text-lg"}`}
        />
        {sufijo ? <span className="pr-3 text-tinta-suave">{sufijo}</span> : null}
      </div>
      {error ? (
        <p id={`${id}-error`} className="mt-1 text-sm font-bold text-error">
          {error}
        </p>
      ) : null}
    </div>
  );
}
