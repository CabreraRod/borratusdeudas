"use client";

import { useRouter } from "next/navigation";
import { useCallback, useId, useState } from "react";
import { consultarSituacion, ErrorApi } from "@/lib/api";
import { formatearCuit, MENSAJE_CUIT, soloDigitos, validarCuit } from "@/lib/cuit";
import { guardarResultado } from "@/lib/sesion";
import { AVISO_LEGAL } from "@/lib/textos";
import { AvisoDemora, useDespertarServidor } from "./AvisoDemora";
import { SITE_KEY, Turnstile } from "./Turnstile";

export function ConsultaForm() {
  const router = useRouter();
  const idCampo = useId();
  const [valor, setValor] = useState("");
  const [tocado, setTocado] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [cargando, setCargando] = useState(false);
  const [captcha, setCaptcha] = useState<string | null>(null);
  const onToken = useCallback((t: string | null) => setCaptcha(t), []);
  useDespertarServidor();

  const validacion = validarCuit(valor);
  const completo = soloDigitos(valor).length >= 11;
  // Solo mostramos el error de formato cuando ya terminó de escribir.
  const errorCuit = !validacion.ok && (completo || tocado) ? MENSAJE_CUIT[validacion.motivo] : null;
  const mensaje = errorCuit ?? error;

  async function consultar(e: React.FormEvent) {
    e.preventDefault();
    setTocado(true);
    setError(null);
    if (!validacion.ok) return;
    if (SITE_KEY && !captcha) {
      setError("Esperá un segundo a que termine la verificación de seguridad.");
      return;
    }
    setCargando(true);
    try {
      const r = await consultarSituacion(validacion.digitos, captcha ?? undefined);
      guardarResultado(r);
      router.push("/resultado");
    } catch (err) {
      setError(err instanceof ErrorApi ? err.message : "Algo salió mal. Probá de nuevo.");
      setCargando(false);
      if (SITE_KEY) window.turnstile?.reset();
    }
  }

  return (
    <form onSubmit={consultar} noValidate className="mt-8 rounded-2xl bg-superficie p-5 shadow-[0_1px_0_var(--color-linea),0_0_0_1px_var(--color-linea)] sm:p-6">
      <label htmlFor={idCampo} className="block font-bold">
        Tu CUIL o CUIT
      </label>
      <p id={`${idCampo}-ayuda`} className="text-sm text-tinta-suave">
        Son 11 números. Está en tu recibo de sueldo o en la constancia de ANSES.
      </p>
      <div className="mt-3 flex flex-col gap-3 sm:flex-row">
        <input
          id={idCampo}
          inputMode="numeric"
          autoComplete="off"
          spellCheck={false}
          placeholder="20-12345678-9"
          value={valor}
          onChange={(e) => {
            setValor(formatearCuit(e.target.value));
            setError(null);
          }}
          onBlur={() => valor && setTocado(true)}
          aria-invalid={mensaje ? true : undefined}
          aria-describedby={`${idCampo}-ayuda ${idCampo}-error`}
          className="cifras min-w-0 flex-1 rounded-xl border-2 border-linea bg-fondo px-4 py-3 text-2xl tracking-wide placeholder:text-tinta-suave/50 focus:border-marca focus:outline-none aria-invalid:border-error"
        />
        <button
          type="submit"
          disabled={cargando}
          className="rounded-xl bg-marca px-6 py-3 text-lg font-bold text-white hover:bg-marca-oscura disabled:opacity-70"
        >
          {cargando ? "Consultando…" : "Ver mi situación"}
        </button>
      </div>
      <p id={`${idCampo}-error`} role="alert" className="mt-2 min-h-6 text-error font-bold">
        {mensaje}
      </p>
      {cargando ? <AvisoDemora /> : null}
      <Turnstile onToken={onToken} />
      <p className="mt-1 text-sm text-tinta-suave">{AVISO_LEGAL}</p>
    </form>
  );
}
