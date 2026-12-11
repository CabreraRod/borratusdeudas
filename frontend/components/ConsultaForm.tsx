"use client";

import { useRouter } from "next/navigation";
import { useCallback, useId, useState } from "react";
import { consultarSituacion, ErrorApi } from "@/lib/api";
import { formatearCuit, MENSAJE_CUIT, soloDigitos, validarCuit } from "@/lib/cuit";
import { guardarResultado } from "@/lib/sesion";
import { AVISO_LEGAL } from "@/lib/textos";
import { AvisoDemora, useDespertarServidor } from "./AvisoDemora";
import { Girador } from "./Girador";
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
    <form onSubmit={consultar} noValidate className="rounded-3xl bg-superficie p-6 shadow-elevada sm:p-8">
      <label htmlFor={idCampo} className="block text-lg font-bold text-tinta">
        Tu CUIL o CUIT
      </label>
      <p id={`${idCampo}-ayuda`} className="mt-0.5 text-[0.95rem] text-grafito-suave">
        Son 11 números. Está en tu recibo de sueldo o en la constancia de ANSES.
      </p>
      <div className="mt-4 flex flex-col gap-3">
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
          className="cifras w-full rounded-2xl border-2 border-linea bg-fondo px-4 py-3.5 text-[1.75rem] tracking-[0.04em] text-tinta transition-colors placeholder:text-grafito-suave/45 focus:border-tinta focus:bg-superficie focus:outline-none aria-invalid:border-error"
        />
        <button
          type="submit"
          disabled={cargando}
          aria-busy={cargando}
          className="presionable flex min-h-14 items-center justify-center gap-2.5 rounded-2xl bg-tinta px-6 text-lg font-semibold text-white hover:bg-tinta-hover disabled:cursor-progress"
        >
          {cargando ? (
            <>
              <Girador />
              Consultando al BCRA…
            </>
          ) : (
            "Ver mi situación"
          )}
        </button>
      </div>
      <p id={`${idCampo}-error`} role="alert" className="mt-2 min-h-6 font-semibold text-error">
        {mensaje}
      </p>
      {cargando ? <AvisoDemora /> : null}
      <Turnstile onToken={onToken} />
      <p className="mt-2 border-t border-linea pt-4 text-sm text-grafito-suave">{AVISO_LEGAL}</p>
    </form>
  );
}
