import type { Metadata, Viewport } from "next";
import { Lexend } from "next/font/google";
import Link from "next/link";
import "./globals.css";
import { Medicion } from "@/components/Medicion";
import { Logo } from "@/components/Situacion";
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
  metadataBase: new URL("https://mi-situacion.vercel.app"),
  title: {
    default: "Mi Situación: entendé tus deudas en el BCRA",
    template: "%s · Mi Situación",
  },
  description:
    "Consultá gratis tu situación en la Central de Deudores del BCRA, explicada en palabras simples, y armá un plan para salir de la mora.",
  robots: { index: true, follow: true },
  // Vista previa al compartir. Sin título ni descripción acá: cada página usa
  // los suyos. La imagen es app/opengraph-image.png (fuente: docs/vista-previa.html).
  openGraph: { type: "website", locale: "es_AR", siteName: "Mi Situación" },
  twitter: { card: "summary_large_image" },
};

export const viewport: Viewport = {
  themeColor: "#f7f8fa",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="es-AR" className={fuente.variable}>
      <body className="flex min-h-dvh flex-col antialiased">
        <a
          href="#contenido"
          className="sr-only rounded-lg bg-tinta px-4 py-2 font-semibold text-white focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:z-10"
        >
          Ir al contenido
        </a>
        <header className="mx-auto flex w-full max-w-5xl items-center justify-between gap-4 px-5 pt-5 sm:px-8">
          <Link href="/" className="inline-flex items-center gap-2.5 text-lg font-bold text-tinta no-underline">
            <Logo />
            Mi Situación
          </Link>
          <nav aria-label="Principal">
            <Link
              href="/plan"
              className="rounded-full px-3 py-2 text-[0.95rem] font-medium text-tinta underline-offset-4 hover:underline"
            >
              Plan de pagos
            </Link>
          </nav>
        </header>
        <main id="contenido" className="mx-auto w-full max-w-5xl flex-1 px-5 pb-20 sm:px-8">
          {children}
        </main>
        <footer className="border-t border-linea bg-superficie">
          <div className="mx-auto grid max-w-5xl gap-6 px-5 py-10 text-[0.95rem] text-grafito-suave sm:grid-cols-[1.4fr_1fr] sm:px-8">
            <div className="space-y-2">
              <p className="flex items-center gap-2.5 font-bold text-tinta">
                <Logo className="h-5" />
                Mi Situación
              </p>
              <p className="max-w-md text-pretty">
                Gratis, sin registro y sin publicidad. No guardamos tu CUIL: lo usamos solo para consultar al BCRA.
              </p>
            </div>
            <div className="space-y-2 sm:text-right">
              <p className="text-pretty">{AVISO_LEGAL}</p>
              <p>
                <a
                  href="https://github.com/CabreraRod/borratusdeudas"
                  className="font-medium text-tinta underline underline-offset-4"
                >
                  Código abierto
                </a>
              </p>
            </div>
          </div>
        </footer>
        <Medicion />
      </body>
    </html>
  );
}
