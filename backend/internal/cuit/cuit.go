// Package cuit valida identificadores fiscales argentinos (CUIT, CUIL y CDI).
//
// Un CUIT es dato personal: el tipo está diseñado para que el valor en claro
// solo salga por Digits(). String, GoString y LogValue lo enmascaran, así que
// imprimirlo o loguearlo por descuido no lo filtra.
package cuit

import (
	"errors"
	"log/slog"
	"strings"
)

var (
	ErrLength     = errors.New("cuit: debe tener 11 dígitos")
	ErrNonDigit   = errors.New("cuit: solo se permiten dígitos y guiones")
	ErrFormat     = errors.New("cuit: formato inválido (usar XX-XXXXXXXX-X o 11 dígitos)")
	ErrCheckDigit = errors.New("cuit: dígito verificador inválido")
)

// CUIT es un identificador de 11 dígitos con dígito verificador válido.
// El valor cero es inválido.
type CUIT struct {
	digits string
}

// weights del algoritmo módulo 11 de AFIP/ARCA para los 10 primeros dígitos.
var weights = [10]int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}

// Parse acepta "XXXXXXXXXXX" o "XX-XXXXXXXX-X" (con espacios alrededor).
// Los errores nunca incluyen el valor recibido.
func Parse(s string) (CUIT, error) {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "-") {
		if len(s) != 13 || s[2] != '-' || s[11] != '-' {
			if len(strings.ReplaceAll(s, "-", "")) != 11 {
				return CUIT{}, ErrLength
			}
			return CUIT{}, ErrFormat
		}
		s = s[:2] + s[3:11] + s[12:]
	}
	if len(s) != 11 {
		return CUIT{}, ErrLength
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return CUIT{}, ErrNonDigit
		}
	}
	if checkDigit(s) != int(s[10]-'0') {
		return CUIT{}, ErrCheckDigit
	}
	return CUIT{digits: s}, nil
}

// checkDigit devuelve el dígito verificador esperado, o -1 si el cálculo da
// 10: AFIP nunca asigna esos números (cambia el prefijo a 23/24/33), así que
// un identificador con ese resultado es inválido.
func checkDigit(s string) int {
	sum := 0
	for i, w := range weights {
		sum += int(s[i]-'0') * w
	}
	switch v := 11 - sum%11; v {
	case 11:
		return 0
	case 10:
		return -1
	default:
		return v
	}
}

// Valid informa si c salió de un Parse exitoso.
func (c CUIT) Valid() bool { return c.digits != "" }

// Digits devuelve los 11 dígitos en claro. Es la única salida sin enmascarar:
// usarla solo para armar el request al BCRA o calcular el HMAC.
func (c CUIT) Digits() string { return c.digits }

// String devuelve el CUIT enmascarado: "20-********-6".
func (c CUIT) String() string {
	if !c.Valid() {
		return ""
	}
	return c.digits[:2] + "-********-" + c.digits[10:]
}

// GoString evita que %#v muestre el campo interno.
func (c CUIT) GoString() string { return "cuit.CUIT(" + c.String() + ")" }

// LogValue hace que slog registre siempre la versión enmascarada.
func (c CUIT) LogValue() slog.Value { return slog.StringValue(c.String()) }
