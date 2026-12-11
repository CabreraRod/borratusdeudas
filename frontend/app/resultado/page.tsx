import type { Metadata } from "next";
import { Resultado } from "@/components/Resultado";

export const metadata: Metadata = {
  title: "Tu situación",
  robots: { index: false },
};

export default function PaginaResultado() {
  return <Resultado />;
}
