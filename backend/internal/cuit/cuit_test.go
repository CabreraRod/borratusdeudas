package cuit

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		{"empresa sin guiones", "30546689979", "30546689979", nil},
		{"empresa con guiones", "30-54668997-9", "30546689979", nil},
		{"con espacios alrededor", "  30-54668997-9 ", "30546689979", nil},
		{"persona ficticia", "20-12345678-6", "20123456786", nil},
		{"empresa en concurso", "30-50095962-9", "30500959629", nil},
		{"prefijo 23 con DV 9", "23-12345693-9", "23123456939", nil},
		{"mismo DNI con 20 da resultado 10", "20-12345693-0", "", ErrCheckDigit},
		{"digito verificador incorrecto", "20-12345678-5", "", ErrCheckDigit},
		{"corto", "2012345678", "", ErrLength},
		{"largo", "201234567861", "", ErrLength},
		{"vacio", "", "", ErrLength},
		{"letras", "20-1234567A-6", "", ErrNonDigit},
		{"guiones en otro lugar", "2-01234567-86", "", ErrFormat},
		{"DV que no coincide", "20000000010", "", ErrCheckDigit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Parse(%q) error = %v, want %v", tt.in, err, tt.wantErr)
			}
			if got.Digits() != tt.want {
				t.Errorf("Parse(%q).Digits() = %q, want %q", tt.in, got.Digits(), tt.want)
			}
		})
	}
}

func TestErrorsDoNotContainInput(t *testing.T) {
	for _, in := range []string{"20-12345678-5", "2012345678", "20-1234567A-6"} {
		_, err := Parse(in)
		if err == nil {
			t.Fatalf("Parse(%q) expected error", in)
		}
		if strings.Contains(err.Error(), "12345678") {
			t.Errorf("error %q leaks the input", err)
		}
	}
}

func TestNeverPrintedInClear(t *testing.T) {
	c, err := Parse("20-12345678-6")
	if err != nil {
		t.Fatal(err)
	}
	wrapper := struct{ ID CUIT }{c}

	var logs strings.Builder
	slog.New(slog.NewJSONHandler(&logs, nil)).Info("consulta", "cuit", c, "wrapped", wrapper)

	outputs := map[string]string{
		"%v":       fmt.Sprintf("%v", c),
		"%s":       fmt.Sprintf("%s", c), //nolint:staticcheck // se prueba el verbo %s a propósito
		"%+v":      fmt.Sprintf("%+v", c),
		"%#v":      fmt.Sprintf("%#v", c),
		"struct":   fmt.Sprintf("%+v", wrapper),
		"struct #": fmt.Sprintf("%#v", wrapper),
		"slog":     logs.String(),
	}
	for name, out := range outputs {
		if strings.Contains(out, "12345678") {
			t.Errorf("%s leaks the CUIT: %s", name, out)
		}
	}
	if got := c.String(); got != "20-********-6" {
		t.Errorf("String() = %q, want masked", got)
	}
}

func TestZeroValueIsInvalid(t *testing.T) {
	var c CUIT
	if c.Valid() {
		t.Error("zero CUIT must be invalid")
	}
	if c.String() != "" {
		t.Errorf("zero String() = %q", c.String())
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"30546689979", "30-54668997-9", "", "abc", "20-12345678-6"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		c, err := Parse(s)
		if err != nil {
			return
		}
		// Every accepted value round-trips and passes validation again.
		again, err := Parse(c.Digits())
		if err != nil || again != c {
			t.Fatalf("round trip failed for %q: %v", s, err)
		}
		if len(c.Digits()) != 11 {
			t.Fatalf("accepted %q with %d digits", s, len(c.Digits()))
		}
	})
}
