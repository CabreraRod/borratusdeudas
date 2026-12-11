"use client";

// El resultado pasa de la consulta a /resultado y /plan por sessionStorage:
// así el CUIT nunca aparece en la URL (ni en el historial del navegador ni en
// logs). La respuesta de la API no trae el CUIT ni el nombre de la persona.
// sessionStorage se borra al cerrar la pestaña.

import { useSyncExternalStore } from "react";
import type { Situacion } from "./api";

const CLAVE = "mi-situacion:resultado";
const avisos = new Set<() => void>();

let ultimoTexto: string | null = null;
let ultimoValor: Situacion | null = null;

function leer(): Situacion | null {
  const texto = sessionStorage.getItem(CLAVE);
  if (texto !== ultimoTexto) {
    ultimoTexto = texto;
    try {
      ultimoValor = texto ? (JSON.parse(texto) as Situacion) : null;
    } catch {
      ultimoValor = null;
    }
  }
  return ultimoValor;
}

export function guardarResultado(s: Situacion) {
  sessionStorage.setItem(CLAVE, JSON.stringify(s));
  avisos.forEach((f) => f());
}

export function borrarResultado() {
  sessionStorage.removeItem(CLAVE);
  avisos.forEach((f) => f());
}

function suscribir(f: () => void) {
  avisos.add(f);
  return () => avisos.delete(f);
}

/** undefined mientras se renderiza en el servidor; null si no hay consulta. */
export function useResultado(): Situacion | null | undefined {
  return useSyncExternalStore(suscribir, leer, () => undefined);
}
