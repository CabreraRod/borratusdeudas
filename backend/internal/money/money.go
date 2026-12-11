// Package money representa montos en pesos sin usar punto flotante.
//
// Política de redondeo: este paquete NO redondea. ParseDecimal convierte
// exactamente o devuelve ErrInexact. El redondeo (por ejemplo, al calcular
// intereses en el planner) se hace de forma explícita en quien lo necesite.
package money

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// Cents es un monto en centavos de peso.
type Cents int64

var (
	ErrSyntax   = errors.New("money: número decimal inválido")
	ErrInexact  = errors.New("money: el valor tiene más decimales de los representables")
	ErrOverflow = errors.New("money: el valor no entra en int64")
)

// ParseDecimal interpreta s como un decimal en base 10 ("-123.45") y devuelve
// s × 10^scale como entero exacto. Solo acepta la forma [-]dígitos[.dígitos]
// (sin exponentes). Los decimales que sobran solo se aceptan si son ceros.
//
// Ejemplos con los montos del BCRA:
//
//	ParseDecimal("387797152.0", 5) // miles de pesos -> centavos
//	ParseDecimal("14013405.93", 2) // pesos -> centavos
func ParseDecimal(s string, scale int) (int64, error) {
	if scale < 0 || scale > 18 {
		return 0, errors.New("money: scale fuera de rango [0, 18]")
	}
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	intPart, frac, hasDot := strings.Cut(s, ".")
	if intPart == "" || (hasDot && frac == "") || !allDigits(intPart) || !allDigits(frac) {
		return 0, ErrSyntax
	}
	if len(frac) > scale {
		if strings.Trim(frac[scale:], "0") != "" {
			return 0, ErrInexact
		}
		frac = frac[:scale]
	}
	digits := intPart + frac + strings.Repeat("0", scale-len(frac))

	// Acumulamos en magnitud negativa: el rango negativo de int64 es uno más
	// grande, así entra MinInt64 sin casos especiales.
	limit := int64(-math.MaxInt64)
	if neg {
		limit = math.MinInt64
	}
	var v int64
	for i := range len(digits) {
		d := int64(digits[i] - '0')
		if v < (limit+d)/10 {
			return 0, ErrOverflow
		}
		v = v*10 - d
		if v < limit {
			return 0, ErrOverflow
		}
	}
	if neg {
		return v, nil
	}
	return -v, nil
}

func allDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// String formatea con punto decimal y dos decimales, sin separador de miles:
// "1234.56". El formato para el usuario ($ 1.234,56) es tarea del frontend.
func (c Cents) String() string {
	neg := c < 0
	// uint64 evita el overflow al negar MinInt64.
	u := uint64(c) //nolint:gosec // conversión buscada: el complemento a dos da el módulo correcto al negar
	if neg {
		u = -u
	}
	s := strconv.FormatUint(u/100, 10) + "." + strconv.FormatUint(u%100+100, 10)[1:]
	if neg {
		return "-" + s
	}
	return s
}
