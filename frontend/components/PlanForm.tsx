"use client";

import Link from "next/link";
import { useId, useRef, useState } from "react";
import { calcularPlan, ErrorApi, evaluarOfertas, type RespuestaPlan, type TipoTasa } from "@/lib/api";
import { nombreLegible } from "@/lib/nombres";
import { aCampo, leerPesos, leerTasa, pesos, plural } from "@/lib/pesos";
import { useResultado } from "@/lib/sesion";
import { AYUDA_TASA } from "@/lib/textos";
import { AvisoDemora, useDespertarServidor } from "./AvisoDemora";
import { Campo } from "./Campo";
import { Girador } from "./Girador";
import { IconoFlecha, IconoMas, IconoX } from "./Iconos";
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
  const paraNegociar = delBCRA.filter((e) => e.situacion.codigo >= 3).length;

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
      <form onSubmit={calcular} noValidate className="mt-8 print:hidden">
        {paraNegociar > 0 ? (
          <div className="mb-4 rounded-2xl border border-aviso-borde bg-aviso p-5 text-pretty">
            <p className="font-bold text-tinta">
              {paraNegociar === 1 ? "Una de tus deudas conviene" : `${paraNegociar} de tus deudas conviene`} negociarla
              {paraNegociar === 1 ? "" : "s"} primero.
            </p>
            <p className="mt-1">
              Con más de 90 días de atraso, el monto y la cuota dependen de lo que arregles con la entidad.{" "}
              <Link href="/mensaje?para=refinanciar" className="font-semibold text-tinta underline underline-offset-4">
                Pedí una propuesta
              </Link>{" "}
              y volvé con esos números.
            </p>
          </div>
        ) : null}
        {delBCRA.length > 0 ? (
          <div className="mb-6 flex flex-col gap-4 rounded-2xl bg-tinta-clara p-5 sm:flex-row sm:items-center sm:justify-between">
            <p className="text-pretty">
              Podés empezar con {delBCRA.length === 1 ? "la deuda" : `las ${delBCRA.length} deudas`} que informó el BCRA
              y corregir los montos con tu último resumen.
            </p>
            <button
              type="button"
              onClick={precargar}
              className="presionable min-h-11 shrink-0 rounded-xl bg-tinta px-4 font-semibold text-white hover:bg-tinta-hover"
            >
              Usar mis deudas del BCRA
            </button>
          </div>
        ) : null}

        <ol className="space-y-4">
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
          className="presionable mt-4 inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-2xl border-2 border-dashed border-linea-fuerte font-semibold text-tinta hover:border-tinta"
        >
          <IconoMas className="size-5" />
          Agregar otra deuda
        </button>

        <div className="mt-8 rounded-3xl bg-superficie p-6 shadow-elevada sm:p-8">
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
            aria-busy={cargando}
            className="presionable mt-5 flex min-h-14 w-full items-center justify-center gap-2.5 rounded-2xl bg-tinta px-6 text-lg font-semibold text-white hover:bg-tinta-hover disabled:cursor-progress"
          >
            {cargando ? (
              <>
                <Girador />
                Calculando…
              </>
            ) : (
              "Calcular mi plan"
            )}
          </button>
          {cargando ? <AvisoDemora /> : null}
          {errorGeneral ? (
            <div role="alert" className="mt-3">
              <p className="font-semibold text-error">{errorGeneral.texto}</p>
              {errorGeneral.minimo ? (
                <button
                  type="button"
                  className="mt-2 min-h-11 font-semibold text-tinta underline underline-offset-4"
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
    <li className="rounded-2xl bg-superficie p-5 shadow-tarjeta sm:p-6">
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
            className="w-full border-b-2 border-linea bg-transparent pb-1.5 text-lg font-bold text-tinta placeholder:font-normal placeholder:text-grafito-suave/70 focus:border-tinta focus:outline-none"
          />
        </div>
        {quitar ? (
          <button
            type="button"
            onClick={quitar}
            aria-label={`Quitar la deuda ${n}`}
            className="presionable -mt-1 -mr-2 grid size-11 shrink-0 place-items-center rounded-full text-grafito-suave hover:bg-fondo hover:text-tinta"
          >
            <IconoX className="size-5" />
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
              className="min-h-[3.25rem] rounded-xl border-2 border-linea bg-fondo px-3 font-semibold text-tinta focus:border-tinta focus:outline-none"
            >
              <option value="CFT">CFT</option>
              <option value="TNA">TNA</option>
            </select>
          </div>
        </div>
        <details className="desplegable mt-2 text-[0.95rem]">
          <summary className="inline-flex min-h-11 items-center gap-1 font-medium text-tinta">
            <IconoFlecha className="flecha size-4" />
            ¿Dónde encuentro la tasa?
          </summary>
          <p className="max-w-prose border-l-4 border-tinta-clara pl-3 text-pretty text-grafito-suave">{AYUDA_TASA}</p>
        </details>
        <SinTasa
          id={id}
          saldo={f.saldo}
          cuota={f.minimo}
          onTasa={(tna) => {
            cambiar(f.clave, "tasa", tna);
            cambiar(f.clave, "tipo", "TNA");
          }}
        />
      </div>
    </li>
  );
}

/**
 * Si es un préstamo en cuotas, la tasa sale de lo que falta pagar: es la misma
 * cuenta que la de una oferta.
 */
function SinTasa({
  id,
  saldo,
  cuota,
  onTasa,
}: {
  id: string;
  saldo: string;
  cuota: string;
  onTasa: (tna: string) => void;
}) {
  const [faltan, setFaltan] = useState("");
  const [aviso, setAviso] = useState<{ texto: string; mal?: boolean } | null>(null);
  const [cargando, setCargando] = useState(false);

  async function calcular() {
    const deuda = leerPesos(saldo);
    const valorCuota = leerPesos(cuota);
    const cuotas = /^\d{1,3}$/.test(faltan.trim()) ? Number(faltan) : 0;
    if (!deuda || !valorCuota || cuotas < 1) {
      setAviso({ texto: "Completá cuánto debés, la cuota y cuántas te faltan.", mal: true });
      return;
    }
    setCargando(true);
    setAviso(null);
    try {
      const { ofertas } = await evaluarOfertas({ deuda, ofertas: [{ anticipo: "0", cuotas, valorCuota }] });
      const { tna, diferenciaCentavos } = ofertas[0];
      if (diferenciaCentavos < 0) {
        setAviso({
          texto: `${plural(cuotas, "cuota", "cuotas")} de ese valor no llegan a cubrir lo que debés. Revisá los números.`,
          mal: true,
        });
        return;
      }
      onTasa(String(tna).replace(".", ","));
      setAviso({ texto: "Listo: calculamos la tasa con tus cuotas." });
    } catch (err) {
      setAviso({ texto: err instanceof ErrorApi ? err.message : "Algo salió mal. Probá de nuevo.", mal: true });
    } finally {
      setCargando(false);
    }
  }

  return (
    <details className="desplegable text-[0.95rem]">
      <summary className="inline-flex min-h-11 items-center gap-1 font-medium text-tinta">
        <IconoFlecha className="flecha size-4" />
        Es un préstamo y no encuentro la tasa
      </summary>
      <div className="border-l-4 border-tinta-clara pl-3">
        <div className="flex items-end gap-2">
          <div className="min-w-0 flex-1">
            <Campo
              id={`${id}-faltan`}
              etiqueta="¿Cuántas cuotas te faltan?"
              valor={faltan}
              onChange={(v) => {
                setFaltan(v);
                setAviso(null);
              }}
              entero
            />
          </div>
          <button
            type="button"
            onClick={calcular}
            disabled={cargando}
            className="presionable min-h-[3.25rem] shrink-0 rounded-xl border-2 border-tinta px-4 font-semibold text-tinta hover:bg-tinta-clara disabled:cursor-progress"
          >
            {cargando ? "Calculando…" : "Calcularla"}
          </button>
        </div>
        <p role="status" className={`mt-2 font-semibold empty:hidden ${aviso?.mal ? "text-error" : "text-sit-ok-tinta"}`}>
          {aviso?.texto}
        </p>
      </div>
    </details>
  );
}
