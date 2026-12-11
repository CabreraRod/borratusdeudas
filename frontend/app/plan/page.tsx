import type { Metadata } from "next";
import { PlanForm } from "@/components/PlanForm";

export const metadata: Metadata = {
  title: "Tu plan para salir de las deudas",
  description: "Cargá tus deudas y lo que podés pagar por mes, y te decimos en qué orden pagarlas y cuándo terminás.",
};

export default function PaginaPlan() {
  return (
    <div className="pt-8">
      <h1 className="text-[2rem] leading-[1.12] font-bold tracking-tight text-balance sm:text-[2.6rem]">
        ¿Cómo salgo de mis deudas?
      </h1>
      <p className="mt-3 max-w-prose text-lg text-tinta-suave text-pretty">
        Cargá cada deuda con los datos de tu último resumen y cuánto podés pagar por mes. Te decimos en qué orden
        pagarlas, cuándo terminás y cuánto ahorrás en intereses.
      </p>
      <PlanForm />
    </div>
  );
}
