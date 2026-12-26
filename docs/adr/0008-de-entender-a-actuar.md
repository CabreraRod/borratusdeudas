# ADR 0008: De entender a actuar (ofertas y mensajes)

**Estado:** aceptada · **Fecha:** 2026-12

## Contexto

El MVP explicaba bien la situación, pero el único paso siguiente era el plan de pagos. Ese plan supone deudas vigentes, con cuota y tasa conocidas. A partir de la situación 3 eso no se cumple: el monto y la cuota dependen de lo que se negocie. A quien más ayuda necesitaba le decíamos «negociá» y lo mandábamos a un formulario que no podía completar.

## Decisión

Cada deuda atrasada lleva a su paso siguiente, y hay dos herramientas nuevas que también sirven sin poner el CUIL.

**`/oferta`: cuánto cuesta de verdad una refinanciación** (`POST /api/v1/oferta`, `planner.EvaluateOffer`).

- La tasa implícita sale por búsqueda binaria sobre enteros, con el mismo redondeo mensual que los planes. Un property test verifica que un plan con esa tasa y esa cuota termina en las cuotas ofrecidas.
- Solo la conversión a TNA y TEA, para mostrar, usa float.
- La misma cuenta resuelve «no encuentro la tasa» en el plan: con saldo, cuota y cuotas restantes.
- No descuenta la inflación. Habría que suponer un número a futuro, y un supuesto errado cambia la decisión. La página lo aclara.

**`/mensaje`: qué decirle a la entidad** (`frontend/lib/mensajes.ts`).

- Son plantillas fijas armadas en el navegador. No pasan por la API ni se envían: la persona copia y manda.
- El nombre y el DNI quedan como `[corchetes]`. Pedirlos rompería el [ADR 0004](0004-privacidad-hmac.md) sin necesidad.
- Reconocer una deuda reinicia la prescripción (Código Civil y Comercial, art. 2545). Por eso el pedido de información dice que no la reconoce, y los que sí pueden leerse como reconocimiento muestran un aviso antes.
- Las fuentes están en el encabezado del archivo. **Si se toca un texto legal, hay que volver a verificarlas.**

En la URL viajan solo el tipo de mensaje y la posición de la deuda en la lista (`?para=quita&deuda=2`), nunca la entidad ni el monto.

## Alternativas descartadas

- **Generar los mensajes con IA:** mandaría datos de deudas a un tercero, y un error legal inventado puede costarle plata a alguien. Seis plantillas verificadas cubren los casos.
- **Decir «te conviene» o «no te conviene»:** depende de cosas que no sabemos (ingresos, juicio en curso, antigüedad). Mostramos el costo y con qué compararlo.
- **Calcular si una deuda está prescripta:** depende de hechos que la Central de Deudores no informa. Sería asesoramiento legal.

## Consecuencias

- `ofertas_total{result}` cuenta el uso; los mensajes no se miden más allá de la visita a `/mensaje`.
- La prioridad de pago ahora la informa la API (`prioridad`). Antes el front la deducía del orden en que se terminan las deudas, y podía recomendar la más barata.
