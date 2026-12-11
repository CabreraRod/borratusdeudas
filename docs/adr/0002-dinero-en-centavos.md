# ADR 0002: Dinero en centavos `int64` en lugar de float

**Estado:** aceptada · **Fecha:** 2026-12

## Contexto

El planner simula meses de pagos con intereses compuestos y compara dos estrategias por la diferencia en pesos. Con `float64` los errores de representación (0,1 + 0,2 ≠ 0,3) se acumulan mes a mes. El resultado sería un cronograma que no cierra al centavo, o una comparación que diga "ahorrás $0,0000001".

Además, el BCRA informa los montos **en miles de pesos** (confirmado con requests reales y el manual), así que hay una conversión de unidades en la frontera.

## Decisión

- Tipo `money.Cents` (`int64`) para todo monto. Rango: ±92 billones de pesos, sobra para cualquier deuda.
- La conversión del BCRA (miles de $ → centavos) se hace una sola vez, al decodificar (`bcra/dto.go`), con escala explícita. El JSON viaja en centavos y el front formatea.
- Las tasas tampoco son float: `planner.MonthlyRate` es una tasa efectiva mensual en punto fijo (`int64` con 12 decimales). El interés de un mes se calcula con multiplicación de 128 bits (`math/bits`), sin overflow para saldos de hasta $10 billones (`planner.MaxTotal`) y tasas de hasta 10.000 % anual, y **se redondea a centavos en un único lugar**: la mitad hacia arriba, como un resumen bancario.
- La conversión de lo que el usuario lee en su resumen a tasa mensual vive aislada en `planner/rate.go`:
  - TNA: nominal, ÷ 12, en enteros.
  - TEA/CFT: efectiva anual, (1+a)^(1/12) − 1. Es el único paso en float y se calcula con `Expm1`/`Log1p` para no perder precisión con tasas chicas.
  - TEM: se usa tal cual.

## Alternativas descartadas

- **`float64` para montos:** el error se acumula.
- **Librería decimal (`shopspring/decimal`, `big.Rat`):** es correcta, pero más lenta y con API más pesada. Con un solo punto de redondeo y cotas de entrada validadas, `int64` alcanza y se puede razonar sobre él.

## Consecuencias

- El redondeo se capitaliza: un centavo redondeado en el mes 1 genera interés después. Los property tests lo encontraron (avalancha pagaba $0,72 más que bola de nieve con tasas de ~170 % anual). La tolerancia del test ahora se calcula como cota del error compuesto, en lugar de un número fijo (`roundingBound`).
- Los property tests (rapid, 20.000 casos en CI) verifican que el total pagado nunca baja del saldo, que ningún saldo queda negativo, que el plan siempre termina y que avalancha ≤ bola de nieve en intereses.
