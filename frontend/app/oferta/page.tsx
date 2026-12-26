import type { Metadata } from "next";
import { Suspense } from "react";
import { OfertaForm, OfertaFormInicial } from "@/components/OfertaForm";

export const metadata: Metadata = {
  title: "¿Me conviene esta refinanciación?",
  description:
    "Poné cuánto debés y las cuotas que te ofrecen: te mostramos cuánto pagás de más y la tasa real, para decidir antes de firmar.",
};

export default function PaginaOferta() {
  return (
    <div className="mx-auto max-w-3xl pt-8 sm:pt-16">
      <h1 className="text-[2.3rem] leading-[1.06] font-bold tracking-[-0.02em] sm:text-5xl">
        ¿Me conviene lo que me ofrecen?
      </h1>
      <p className="mt-4 max-w-prose text-lg text-pretty">
        Te ofrecen refinanciar «en cuotas accesibles». Poné los números y mirá cuánto te cobran de verdad, antes de
        decir que sí.
      </p>
      <Suspense fallback={<OfertaFormInicial />}>
        <OfertaForm />
      </Suspense>
    </div>
  );
}
