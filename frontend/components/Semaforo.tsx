import type { Entidad, Severidad } from "@/lib/api";
import { pesos, plural } from "@/lib/pesos";
import { ESCALA, SITUACIONES } from "@/lib/textos";
import { COLOR } from "./Situacion";

export type Tramo = { severidad: Severidad; deudas: number; montoCentavos: number };

/** Agrupa las deudas por situación, en el orden de la escala (de mejor a peor). */
export function contarPorSituacion(entidades: Entidad[]): Tramo[] {
  return ESCALA.map((sev) => {
    const de = entidades.filter((e) => e.situacion.severidad === sev);
    return { severidad: sev, deudas: de.length, montoCentavos: de.reduce((s, e) => s + e.montoCentavos, 0) };
  });
}

/**
 * Tu semáforo: los cinco tramos de la escala, con cuántas deudas tenés en cada
 * uno y una marca en el peor. Es la pieza central del resultado: de un vistazo
 * se ve si estás en verde o en rojo, y cuánto pesa cada parte.
 */
export function SemaforoTuyo({ tramos, peor }: { tramos: Tramo[]; peor?: Severidad }) {
  const resumen = tramos
    .filter((t) => t.deudas > 0)
    .map((t) => `${plural(t.deudas, "deuda", "deudas")} en «${SITUACIONES[t.severidad].nombre}»`)
    .join(", ");

  return (
    <figure className="mt-7">
      <figcaption className="sr-only">
        Tus deudas según la escala del BCRA: {resumen || "ninguna"}.
        {peor ? ` Tu peor situación es «${SITUACIONES[peor].nombre}».` : ""}
      </figcaption>
      <div aria-hidden className="grid grid-cols-5 gap-1.5">
        {tramos.map((t, i) => {
          const c = COLOR[t.severidad];
          const tiene = t.deudas > 0;
          const esPeor = t.severidad === peor;
          return (
            <div key={t.severidad} className="relative min-w-0 pt-5">
              {esPeor ? (
                <span className="semaforo-marca absolute inset-x-0 top-1 flex justify-center">
                  <span className="size-0 border-x-[7px] border-t-[9px] border-x-transparent border-t-tinta" />
                </span>
              ) : null}
              <div
                className={`semaforo-tramo h-4 ${i === 0 ? "rounded-l-full" : ""} ${i === 4 ? "rounded-r-full" : ""} ${
                  tiene ? c.pleno : c.claro
                }`}
                style={{ animationDelay: `${i * 80}ms` }}
              />
              <p
                className={`mt-2 text-sm leading-tight ${tiene ? `font-semibold ${c.tinta}` : "text-grafito-suave"} ${
                  esPeor ? "underline decoration-2 underline-offset-[3px]" : ""
                }`}
              >
                <span className="cifras sm:hidden">{i + 1}</span>
                <span className="hidden sm:inline">{SITUACIONES[t.severidad].nombre}</span>
              </p>
              <p className={`mt-0.5 text-lg leading-none font-bold cifras sm:text-xl ${tiene ? "text-tinta" : "text-linea-fuerte"}`}>
                {t.deudas}
              </p>
            </div>
          );
        })}
      </div>
    </figure>
  );
}

/** Tabla compacta: cuánta plata hay en cada tramo. Solo los tramos con deudas. */
export function MontosPorTramo({ tramos }: { tramos: Tramo[] }) {
  const conDeuda = tramos.filter((t) => t.deudas > 0);
  const total = conDeuda.reduce((s, t) => s + t.montoCentavos, 0) || 1;
  return (
    <div className="mt-6">
      {/* La barra de plata: el ancho de cada tramo es su parte del total. */}
      <div aria-hidden className="flex h-2.5 overflow-hidden rounded-full bg-linea">
        {conDeuda.map((t) => (
          <div
            key={t.severidad}
            className={COLOR[t.severidad].pleno}
            style={{ width: `${Math.max(1.5, (t.montoCentavos / total) * 100)}%` }}
          />
        ))}
      </div>
      <dl className="mt-3 grid gap-x-6 gap-y-1.5 sm:grid-cols-2">
        {conDeuda.map((t) => (
          <div key={t.severidad} className="flex items-baseline justify-between gap-3 text-[0.95rem]">
            <dt className="flex items-center gap-2">
              <span aria-hidden className={`size-2.5 shrink-0 rounded-full ${COLOR[t.severidad].pleno}`} />
              {SITUACIONES[t.severidad].nombre}
            </dt>
            <dd className="font-semibold text-tinta cifras">{pesos(t.montoCentavos)}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}
