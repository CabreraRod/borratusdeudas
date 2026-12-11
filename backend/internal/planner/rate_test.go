package planner

import (
	"errors"
	"math"
	"testing"

	"github.com/CabreraRod/borratusdeudas/backend/internal/money"
)

func TestParseRate(t *testing.T) {
	tests := []struct {
		name    string
		kind    RateKind
		in      string
		want    MonthlyRate
		wantErr error
	}{
		{"TEM 1%", TEM, "1", 10_000_000_000, nil},
		{"TNA 12% = 1% mensual", TNA, "12", 10_000_000_000, nil},
		{"TNA con coma decimal", TNA, "120,5", 100_416_666_667, nil}, // 120.5/12 = 10.041666...% redondeado
		{"TNA 0", TNA, "0", 0, nil},
		// Valores TEA de referencia calculados con decimal de 50 dígitos (Python).
		{"TEA 12,682503% ~ 1% mensual", TEA, "12.682503", 9_999_999_990, nil},
		{"CFTEA 300% -> 12,246% mensual", TEA, "300", 122_462_048_309, nil},
		{"TEA 0", TEA, "0", 0, nil},
		{"negativa", TNA, "-5", 0, ErrInvalidRate},
		{"absurda", TNA, "100000", 0, ErrInvalidRate},
		{"texto", TNA, "abc", 0, ErrInvalidRate},
		{"vacía", TEA, "", 0, ErrInvalidRate},
		{"tipo desconocido", RateKind(9), "10", 0, ErrInvalidRate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRate(tt.kind, tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseRate(%v, %q) error = %v, want %v", tt.kind, tt.in, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseRate(%v, %q) = %d, want %d", tt.kind, tt.in, got, tt.want)
			}
		})
	}
}

// Componer 12 meses de la tasa mensual tiene que devolver la TEA original.
func TestTEARoundTrip(t *testing.T) {
	for _, tea := range []string{"1", "45", "99.9", "250", "1000", "5000"} {
		r, err := ParseRate(TEA, tea)
		if err != nil {
			t.Fatal(err)
		}
		annual := math.Pow(1+float64(r)/RateScale, 12) - 1
		want, _ := money.ParseDecimal(tea, 6)
		if diff := math.Abs(annual*100 - float64(want)/1e6); diff > 1e-6 {
			t.Errorf("TEA %s%%: compuesta da %.9f%% (diff %g)", tea, annual*100, diff)
		}
	}
}

func TestInterest(t *testing.T) {
	tests := []struct {
		name    string
		rate    MonthlyRate
		balance money.Cents
		want    money.Cents
	}{
		{"1% de $1000", 10_000_000_000, 100_000, 1_000},
		{"tasa cero", 0, 100_000, 0},
		{"saldo cero", 10_000_000_000, 0, 0},
		{"fracción chica baja", 5_000_000_000, 1, 0},          // 0.005 centavos -> 0
		{"medio centavo exacto sube", RateScale / 2, 1, 1},    // 0.5 cent -> 1
		{"apenas menos de medio baja", RateScale/2 - 1, 1, 0}, // 0.4999 -> 0
		{"monto máximo sin overflow", 8_400_000_000_000, MaxTotal, 8_400_000_000_000_000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.rate.Interest(tt.balance); got != tt.want {
				t.Errorf("Interest(%d) = %d, want %d", tt.balance, got, tt.want)
			}
		})
	}
}
