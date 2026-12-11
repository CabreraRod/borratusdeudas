import { ConsultaForm } from "@/components/ConsultaForm";
import { EscalaSituaciones } from "@/components/EscalaSituaciones";

export default function Inicio() {
  return (
    <div className="pt-10 sm:pt-16">
      <h1 className="text-[2.1rem] leading-[1.1] font-bold tracking-tight sm:text-5xl text-balance">
        ¿Cómo estás en el BCRA?
      </h1>
      <p className="mt-4 max-w-prose text-lg text-tinta-suave text-pretty">
        Poné tu CUIL y te mostramos qué informan los bancos sobre vos en la Central de Deudores, explicado en
        palabras simples. Si tenés deudas atrasadas, te ayudamos a armar un plan para salir.
      </p>

      <ConsultaForm />

      <section className="mt-16" aria-labelledby="que-es">
        <h2 id="que-es" className="text-xl font-bold">
          Qué es la Central de Deudores
        </h2>
        <p className="mt-2 max-w-prose text-pretty">
          Todos los meses, cada banco, tarjeta y financiera le informa al Banco Central cuánto le debés y si estás al
          día. Esa lista es pública, y es lo que miran cuando pedís un préstamo o una tarjeta. Cada deuda tiene una
          situación del 1 al 5:
        </p>
        <EscalaSituaciones />
      </section>
    </div>
  );
}
