import type { Situacion } from "@/lib/api";
import { mesCorto, periodoLargo, pesos } from "@/lib/pesos";
import { SITUACIONES } from "@/lib/textos";
import { COLOR } from "./Situacion";

/**
 * La tira de meses: el alto de cada barra es cuánto debías ese mes y el color,
 * tu peor situación. De un vistazo se ve si la deuda crece y si venís mejor.
 */
export function Historial({ meses }: { meses: Situacion["historial"] }) {
  if (meses.length === 0) return null;
  const max = Math.max(...meses.map((m) => m.totalCentavos), 1);
  const primero = meses[0].periodo;
  const ultimo = meses[meses.length - 1].periodo;

  return (
    <figure className="mt-4">
      <div className="flex h-40 items-end gap-[3px] border-b border-linea-fuerte" aria-hidden>
        {meses.map((m, i) => {
          const sinDatos = m.peorSituacion.severidad === "sin_info";
          const alto = sinDatos ? 6 : Math.max(10, Math.round((m.totalCentavos / max) * 100));
          return (
            <div
              key={m.periodo}
              title={`${periodoLargo(m.periodo)}: ${SITUACIONES[m.peorSituacion.severidad].nombre}${sinDatos ? "" : `, ${pesos(m.totalCentavos)}`}`}
              className={`tira-mes flex-1 rounded-t-[3px] ${COLOR[m.peorSituacion.severidad].pleno} ${sinDatos ? "opacity-70" : ""}`}
              style={{ height: `${alto}%`, animationDelay: `${i * 22}ms` }}
            />
          );
        })}
      </div>
      <div className="mt-1.5 flex justify-between text-sm text-grafito-suave" aria-hidden>
        <span>
          {mesCorto(primero)} {primero.slice(0, 4)}
        </span>
        <span>
          {mesCorto(ultimo)} {ultimo.slice(0, 4)}
        </span>
      </div>
      <figcaption className="mt-3 text-sm text-grafito-suave">
        Cada barra es un mes: la altura es cuánto debías y el color, tu peor situación ese mes. Las barras grises
        bajitas son meses sin datos.
      </figcaption>

      {/* La misma información para lectores de pantalla. El sr-only va en un div: una
          tabla no respeta el ancho de 1px y ensanchaba la página en el celular. */}
      <div className="sr-only">
        <table>
          <caption>Historial mes a mes</caption>
          <thead>
            <tr>
              <th>Mes</th>
              <th>Peor situación</th>
              <th>Total</th>
            </tr>
          </thead>
          <tbody>
            {meses.map((m) => (
              <tr key={m.periodo}>
                <td>{periodoLargo(m.periodo)}</td>
                <td>{SITUACIONES[m.peorSituacion.severidad].nombre}</td>
                <td>{m.peorSituacion.severidad === "sin_info" ? "sin datos" : pesos(m.totalCentavos)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </figure>
  );
}
