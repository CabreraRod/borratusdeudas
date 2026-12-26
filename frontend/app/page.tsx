import Link from "next/link";
import { ConsultaForm } from "@/components/ConsultaForm";
import { EscalaSituaciones } from "@/components/EscalaSituaciones";
import { IconoCandado, IconoFlecha, IconoRegalo, IconoSinCuenta } from "@/components/Iconos";

const GARANTIAS = [
  { icono: IconoRegalo, texto: "Gratis, siempre" },
  { icono: IconoSinCuenta, texto: "Sin registro" },
  { icono: IconoCandado, texto: "No guardamos tu CUIL" },
];

const PASOS = [
  {
    titulo: "Poné tu CUIL",
    texto: "Consultamos la Central de Deudores del BCRA, la misma lista que miran los bancos.",
  },
  {
    titulo: "Entendé cada deuda",
    texto: "Te mostramos quién te informa, cuánto debés y qué significa tu situación, sin códigos.",
  },
  {
    titulo: "Hacé algo al respecto",
    texto: "Para cada deuda te damos el paso siguiente: qué pedirle al banco o en qué orden pagar.",
  },
];

const HERRAMIENTAS = [
  {
    href: "/oferta",
    pregunta: "Me ofrecieron refinanciar",
    texto: "Mirá cuánto te cobran de verdad antes de decir que sí.",
  },
  {
    href: "/mensaje",
    pregunta: "No sé qué decirle al banco",
    texto: "Mensajes listos para pedir cuotas, negociar una quita o corregir un dato.",
  },
  {
    href: "/plan",
    pregunta: "Tengo varias deudas y no sé por dónde empezar",
    texto: "Te decimos cuál pagar primero y qué mes terminás.",
  },
];

export default function Inicio() {
  return (
    <>
      <section className="grid items-start gap-10 pt-10 sm:pt-16 lg:grid-cols-[1.1fr_1fr] lg:gap-14 lg:pt-20">
        <div className="lg:pt-6">
          <h1 className="text-[2.6rem] leading-[1.04] font-bold tracking-[-0.02em] sm:text-6xl">
            ¿Cómo estás en el BCRA?
          </h1>
          <p className="mt-5 max-w-[34rem] text-lg text-pretty sm:text-xl">
            Poné tu CUIL y te mostramos qué informan los bancos sobre vos en la Central de Deudores, explicado en
            palabras simples. Si tenés deudas atrasadas, te ayudamos a armar un plan para salir.
          </p>
          <ul className="mt-7 flex flex-wrap gap-x-6 gap-y-3 text-[0.95rem] font-medium text-tinta">
            {GARANTIAS.map(({ icono: Icono, texto }) => (
              <li key={texto} className="flex items-center gap-2">
                <Icono className="size-5 text-grafito-suave" />
                {texto}
              </li>
            ))}
          </ul>
        </div>
        <ConsultaForm />
      </section>

      <section className="mt-20 sm:mt-28" aria-labelledby="que-es">
        <div className="max-w-2xl">
          <h2 id="que-es" className="text-2xl font-bold sm:text-3xl">
            Qué es la Central de Deudores
          </h2>
          <p className="mt-3 text-pretty">
            Todos los meses, cada banco, tarjeta y financiera le informa al Banco Central cuánto le debés y si estás
            al día. Esa lista es pública, y es lo que miran cuando pedís un préstamo, una tarjeta o hasta un alquiler.
            Cada deuda tiene una situación del 1 al 5. Tocá cada una para ver qué significa.
          </p>
        </div>
        <div className="max-w-3xl">
          <EscalaSituaciones />
        </div>
      </section>

      <section className="mt-20 sm:mt-28" aria-labelledby="como-funciona">
        <h2 id="como-funciona" className="text-2xl font-bold sm:text-3xl">
          Cómo funciona
        </h2>
        <ol className="mt-6 grid gap-6 sm:grid-cols-3 sm:gap-8">
          {PASOS.map((p, i) => (
            <li key={p.titulo} className="border-t-2 border-tinta pt-4">
              <p className="text-sm font-semibold text-grafito-suave">
                Paso <span className="cifras">{i + 1}</span>
              </p>
              <h3 className="mt-1 text-lg font-bold">{p.titulo}</h3>
              <p className="mt-1.5 text-pretty text-grafito-suave">{p.texto}</p>
            </li>
          ))}
        </ol>
      </section>

      <section className="mt-20 sm:mt-28" aria-labelledby="herramientas">
        <h2 id="herramientas" className="text-2xl font-bold sm:text-3xl">
          ¿Ya sabés cómo estás?
        </h2>
        <p className="mt-2 text-pretty">Esto lo podés usar sin poner tu CUIL.</p>
        <ul className="mt-6 divide-y divide-linea overflow-hidden rounded-3xl bg-superficie shadow-tarjeta">
          {HERRAMIENTAS.map((h) => (
            <li key={h.href}>
              <Link
                href={h.href}
                className="group flex items-center gap-4 px-5 py-5 no-underline transition-colors hover:bg-tinta-clara sm:px-8"
              >
                <span className="min-w-0 flex-1">
                  <span className="block text-lg font-bold text-balance text-tinta">{h.pregunta}</span>
                  <span className="mt-0.5 block text-pretty text-grafito-suave">{h.texto}</span>
                </span>
                <IconoFlecha className="size-6 shrink-0 text-tinta transition-transform group-hover:translate-x-1" />
              </Link>
            </li>
          ))}
        </ul>
      </section>
    </>
  );
}
