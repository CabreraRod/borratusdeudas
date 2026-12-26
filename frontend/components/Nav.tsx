"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const PAGINAS = [
  { href: "/plan", nombre: "Plan de pagos" },
  { href: "/oferta", nombre: "¿Me conviene?" },
  { href: "/mensaje", nombre: "Qué decirles" },
];

/** En el celular ocupa su propio renglón, repartido en tres. */
export function Nav() {
  const actual = usePathname();
  return (
    <nav aria-label="Principal" className="w-full sm:w-auto print:hidden">
      <ul className="flex justify-between gap-1 border-b border-linea pb-1 sm:border-0 sm:pb-0">
        {PAGINAS.map((p) => (
          <li key={p.href}>
            <Link
              href={p.href}
              aria-current={actual === p.href ? "page" : undefined}
              className="inline-flex min-h-11 items-center text-[0.95rem] font-medium whitespace-nowrap text-tinta underline-offset-[6px] hover:underline aria-[current=page]:font-bold aria-[current=page]:underline aria-[current=page]:decoration-2 sm:px-3"
            >
              {p.nombre}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
