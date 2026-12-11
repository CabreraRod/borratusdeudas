package money

import (
	"errors"
	"math"
	"math/big"
	"strconv"
	"testing"
)

func TestParseDecimal(t *testing.T) {
	tests := []struct {
		in      string
		scale   int
		want    int64
		wantErr error
	}{
		// Deudas BCRA: miles de pesos -> centavos (scale 5).
		{"387797152.0", 5, 38_779_715_200_000, nil},
		{"87.0", 5, 8_700_000, nil},
		{"0.0", 5, 0, nil},
		{"59", 5, 5_900_000, nil},
		{"1.5", 5, 150_000, nil},
		{"0.00001", 5, 1, nil},
		// Cheques BCRA: pesos -> centavos (scale 2).
		{"14013405.93", 2, 1_401_340_593, nil},
		{"716647.5", 2, 71_664_750, nil},
		{"115000.00", 2, 11_500_000, nil},
		{"1.230", 2, 123, nil}, // ceros de más: exacto, se acepta
		{"-12.34", 2, -1234, nil},
		// Nunca se redondea en silencio.
		{"1.235", 2, 0, ErrInexact},
		{"0.000001", 5, 0, ErrInexact},
		// Sintaxis que JSON permite pero no esperamos, o que no es número.
		{"1e3", 2, 0, ErrSyntax},
		{"", 2, 0, ErrSyntax},
		{"-", 2, 0, ErrSyntax},
		{".5", 2, 0, ErrSyntax},
		{"5.", 2, 0, ErrSyntax},
		{"1,5", 2, 0, ErrSyntax},
		{"NaN", 2, 0, ErrSyntax},
		// Bordes de int64.
		{"92233720368547758.07", 2, math.MaxInt64, nil},
		{"-92233720368547758.08", 2, math.MinInt64, nil},
		{"92233720368547758.08", 2, 0, ErrOverflow},
		{"99999999999999999999999", 0, 0, ErrOverflow},
	}
	for _, tt := range tests {
		t.Run(tt.in+"/"+strconv.Itoa(tt.scale), func(t *testing.T) {
			got, err := ParseDecimal(tt.in, tt.scale)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseDecimal(%q, %d) error = %v, want %v", tt.in, tt.scale, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseDecimal(%q, %d) = %d, want %d", tt.in, tt.scale, got, tt.want)
			}
		})
	}
}

func TestCentsString(t *testing.T) {
	tests := map[Cents]string{
		0:              "0.00",
		5:              "0.05",
		123456:         "1234.56",
		-1234:          "-12.34",
		math.MinInt64:  "-92233720368547758.08",
		38779715200000: "387797152000.00",
	}
	for in, want := range tests {
		if got := in.String(); got != want {
			t.Errorf("Cents(%d).String() = %q, want %q", int64(in), got, want)
		}
	}
}

// FuzzParseDecimal compara contra math/big: si ParseDecimal acepta un valor,
// tiene que ser exactamente s × 10^scale.
func FuzzParseDecimal(f *testing.F) {
	for _, s := range []string{"387797152.0", "14013405.93", "0.00001", "-1.5", "1e3"} {
		f.Add(s, uint8(2))
		f.Add(s, uint8(5))
	}
	f.Fuzz(func(t *testing.T, s string, scale uint8) {
		sc := int(scale % 10)
		got, err := ParseDecimal(s, sc)
		if err != nil {
			return
		}
		r, ok := new(big.Rat).SetString(s)
		if !ok {
			t.Fatalf("ParseDecimal accepted %q, which big.Rat rejects", s)
		}
		r.Mul(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(sc)), nil)))
		if !r.IsInt() || r.Num().Cmp(big.NewInt(got)) != 0 {
			t.Fatalf("ParseDecimal(%q, %d) = %d, want %s", s, sc, got, r.RatString())
		}
	})
}
