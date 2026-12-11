import type { Metadata, Viewport } from "next";
import { Lexend } from "next/font/google";
import Link from "next/link";
import "./globals.css";
import { AVISO_LEGAL } from "@/lib/textos";

// Lexend se diseñó para facilitar la lectura (también a quien le cuesta leer):
// el objetivo del sitio es que cualquiera entienda su situación. Elegida sobre
// Atkinson Hyperlegible porque esa usa el cero tachado, que en montos confunde.
const fuente = Lexend({
  subsets: ["latin", "latin-ext"],
  variable: "--font-lexend",
  display: "swap",
});

export const metadata: Metadata = {
  title: {
    default: "Mi Situación: entendé tus deudas en el BCRA",
    template: "%s · Mi Situación",
  },
  description:
    "Consultá gratis tu situación en la Central de Deudores del BCRA, explicada en palabras simples, y armá un plan para salir de la mora.",
  robots: { index: true, follow: true },
};

export const viewport: Viewport = {
  themeColor: "#0b6b57",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="es-AR" className={fuente.variable}>
      <body className="min-h-dvh flex flex-col antialiased">
        <header className="mx-auto w-full max-w-2xl px-5 pt-5">
          <Link href="/" className="inline-flex items-center gap-2 font-bold text-marca-oscura no-underline">
            <span aria-hidden className="grid size-7 place-items-center rounded-full bg-marca text-white text-sm">
              ✓
            </span>
            Mi Situación
          </Link>
        </header>
        <main className="mx-auto w-full max-w-2xl flex-1 px-5 pb-16">{children}</main>
        <footer className="border-t border-linea">
          <div className="mx-auto max-w-2xl px-5 py-6 text-sm text-tinta-suave space-y-2">
            <p>{AVISO_LEGAL}</p>
            <p>
              Gratis, sin registro y sin publicidad. No guardamos tu CUIL: lo usamos solo para consultar al BCRA.
            </p>
          </div>
        </footer>
      </body>
    </html>
  );
}
