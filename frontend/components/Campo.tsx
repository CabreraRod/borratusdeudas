/** Campo de texto con etiqueta, ayuda y error asociados para lectores de pantalla. */
export function Campo({
  id,
  etiqueta,
  ayuda,
  valor,
  error,
  onChange,
  prefijo,
  sufijo,
  grande,
  entero,
  texto,
}: {
  id: string;
  etiqueta: string;
  ayuda?: string;
  valor: string;
  error?: string;
  onChange: (v: string) => void;
  prefijo?: string;
  sufijo?: string;
  grande?: boolean;
  /** Teclado solo de números, sin coma. */
  entero?: boolean;
  /** Texto libre, con teclado de letras. */
  texto?: boolean;
}) {
  return (
    <div>
      <label htmlFor={id} className="block font-semibold text-tinta">
        {etiqueta}
      </label>
      {ayuda ? (
        <p id={`${id}-ayuda`} className="text-sm text-grafito-suave">
          {ayuda}
        </p>
      ) : null}
      <div
        className={`mt-1.5 flex items-center rounded-xl border-2 bg-fondo transition-colors focus-within:border-tinta focus-within:bg-superficie ${
          error ? "border-error" : "border-linea"
        }`}
      >
        {prefijo ? <span className="pl-3 text-grafito-suave">{prefijo}</span> : null}
        <input
          id={id}
          inputMode={texto ? "text" : entero ? "numeric" : "decimal"}
          autoComplete="off"
          value={valor}
          onChange={(e) => onChange(e.target.value)}
          aria-invalid={error ? true : undefined}
          aria-describedby={[ayuda && `${id}-ayuda`, error && `${id}-error`].filter(Boolean).join(" ") || undefined}
          className={`cifras w-full min-w-0 flex-1 bg-transparent px-2 py-2.5 text-tinta focus:outline-none ${grande ? "text-2xl" : "text-lg"}`}
        />
        {sufijo ? <span className="pr-3 text-grafito-suave">{sufijo}</span> : null}
      </div>
      {error ? (
        <p id={`${id}-error`} className="mt-1 text-sm font-semibold text-error">
          {error}
        </p>
      ) : null}
    </div>
  );
}
