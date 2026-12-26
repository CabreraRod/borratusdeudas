import type { Metadata } from "next";
import { PlanForm } from "@/components/PlanForm";

export const metadata: Metadata = {
  title: "Tu plan para salir de las deudas",
  description: "Cargá tus deudas y lo que podés pagar por mes, y te decimos en qué orden pagarlas y cuándo terminás.",
};

export default function PaginaPlan() {
  return (
    <div className="mx-auto max-w-3xl pt-10 sm:pt-16">
      <h1 className="text-[2.3rem] leading-[1.06] font-bold tracking-[-0.02em] sm:text-5xl print:hidden">
        ¿Cómo salgo de mis deudas?
      </h1>
      <p className="mt-4 max-w-prose text-lg text-pretty print:hidden">
        Cargá cada deuda con los datos de tu último resumen y cuánto podés pagar por mes. Te decimos en qué orden
        pagarlas, cuándo terminás y cuánto ahorrás en intereses.
      </p>
      <PlanForm />
    </div>
  );
}
