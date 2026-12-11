# Fixtures del BCRA (Central de Deudores v1.0)

Respuestas **reales** de `https://api.bcra.gob.ar/centraldedeudores/v1.0`, guardadas byte a byte
(sin re-formatear) el 2026-12-11, período informado `202610`. Fuente de verdad del formato: el manual
oficial "APIs Públicas – Central de Deudores v1.0" (BCRA, lanzamiento 29/08/2024).

## Estructura

```
orgs/<nombre>/{Deudas,Historicas,ChequesRechazados}.json   # reales, personas jurídicas
personas/al_dia/*.json                                     # real, persona humana, anonimizado
sintetico/persona_mora/*.json                              # inventado, persona humana
errors/*.json                                              # errores reales
```

| Carpeta | CUIT | Qué cubre |
|---|---|---|
| `orgs/ypf` | 30-54668997-9 | 30 entidades, sit. 1 y 5 (monto chico), cheques 404 |
| `orgs/metalfor` | 30-64616777-5 | Concurso: sit. 1–4, `situacionJuridica`, `recategorizacionOblig`, 369 días de atraso, **1208 cheques** |
| `orgs/garbarino` | 30-54008821-3 | Todo sit. 5, historial 4→5, cheques con decimales |
| `orgs/vicentin` | 30-50095962-9 | Sit. 4 y 5, `recategorizacionOblig`, historial 1→4→5, cheques 404 |
| `orgs/aerolineas` | 30-64140555-4 | Sano: sit. 1 con `fechaSit1` |
| `orgs/mercadolibre` | 30-70308853-4 | Sano, 18 entidades |
| `orgs/telecom` | 30-63945373-8 | Sano, con 1 cheque rechazado (multa paga) |
| `orgs/correo` | 30-70857483-6 | Sano, pocas entidades |
| `personas/al_dia` | 20-11111111-2 (ficticio) | **Persona real, anonimizada con su consentimiento**: 1 entidad en sit. 1, historial con meses en sit. 0 *en el medio* (2026-03, 04 y 06), cheques 404 |
| `errors/` | — | 400 (no tiene 11 dígitos), 404 (sin datos; también un CUIT válido real sin deudas) |

**Sin datos identificables de personas.** Los CUITs de empresas son datos públicos de personas
jurídicas. No se consultan particulares sin su consentimiento: eso contradice la regla de la app
("Consultá solo tu propio CUIL"). `personas/al_dia` es la consulta de una persona que lo pidió, con
`identificacion` y `denominacion` reemplazados por valores ficticios; el resto queda byte a byte.
El otro caso de persona humana es **sintético**: `sintetico/persona_mora`
usa el CUIL ficticio `20-12345678-6` (DV válido) y respeta la forma exacta de la API, con
`ctaPersonal: true` y `denomJuridica` según el manual.

## Hallazgos confirmados

- **Envelope:** éxito `{"status":200,"results":{...}}`; error `{"status":N,"errorMessages":[...]}`.
  El `status` del body coincide con el HTTP status.
- **`monto` en Deudas e Históricas: miles de pesos** (manual). Viene como float JSON siempre entero
  (`387797152.0`) en todos los fixtures. → centavos = `monto × 100 000`.
- **`monto` en ChequesRechazados: pesos con centavos** (`14013405.93`). **Unidad distinta**:
  centavos = `monto × 100`. Ambos se parsean como `json.Number`, nunca como `float64`.
- **`situacion`:** el manual documenta 1–5. El histórico devuelve además **`0` con `monto: 0`**
  cuando la entidad no informó ese mes: repite todas las entidades de los 24 períodos. La `6`
  del SPEC no aparece en el manual ni en los datos.
- **Históricas** trae solo `entidad, situacion, monto, enRevision, procesoJud`. Viene ordenado del
  período más reciente al más viejo (24 períodos).
- **`fechaSit1`:** `"YYYY-MM-DD"` o `null` (null si la entidad no está en sit. 1).
- **`diasAtrasoPago`:** `0` significa "no aplica" (manual), no "al día".
- **Cheques:** `causales[] → entidades[] (entidad = int, agrupador de banco) → detalle[]`.
  `causal` ∈ {`SIN FONDOS`, `DEFECTOS FORMALES`}. `estadoMulta` es `null` cuando hay
  `fechaPagoMulta`; si no, `IMPAGA` / `SUSPENDIDO` / `SUSPENDIDA`. `fechaPago` = cheque levantado.
- **`identificacion`:** número JSON (int), no string.
- **404 = "No se encontró datos para la identificación ingresada."** No es falla: significa
  "sin deudas / sin cheques". Muy común en Cheques.
- **400** solo si no tiene 11 dígitos. El BCRA **no** valida el dígito verificador.
- **500** documentado: `"Se produjo un error al ejecutar la acción."`
- Rate limit por IP (manual, "Control de Tráfico"), sin detalle ni ejemplo de 429.
- Latencias observadas: 0,15–0,4 s (Deudas), ~1,3 s (Históricas), Cheques de Metalfor ~300 KB.
  Detrás de Cloudflare: un error puede llegar como HTML.
