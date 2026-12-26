import type { Metadata } from "next";
import { Suspense } from "react";
import { MensajeForm, MensajeFormInicial } from "@/components/MensajeForm";

export const metadata: Metadata = {
  title: "Qué decirle al banco",
  description:
    "Mensajes listos para pedir un plan de pagos, negociar una quita, corregir un dato del BCRA o frenar un maltrato en la cobranza.",
};

export default function PaginaMensaje() {
  return (
    <div className="mx-auto max-w-3xl pt-8 sm:pt-16">
      <h1 className="text-[2.3rem] leading-[1.06] font-bold tracking-[-0.02em] sm:text-5xl">¿Qué le digo al banco?</h1>
      <p className="mt-4 max-w-prose text-lg text-pretty">
        Elegí qué necesitás y te armamos el mensaje. Lo copiás, completás tus datos y lo mandás vos: acá no se guarda ni
        se envía nada.
      </p>
      <Suspense fallback={<MensajeFormInicial />}>
        <MensajeForm />
      </Suspense>
    </div>
  );
}
