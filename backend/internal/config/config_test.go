package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

const validKey = "MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTIzNDU2Nzg5MDE=" // 32 bytes en base64

func TestDefaults(t *testing.T) {
	c, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != 8080 || c.BCRATimeout != 3*time.Second || c.CacheFreshTTL != 24*time.Hour || c.Env != "development" {
		t.Errorf("defaults = %+v", c)
	}
	if !c.HMACKeyGenerated || len(c.HMACKey) != 32 {
		t.Error("en desarrollo debería generar una clave")
	}
}

func TestOverrides(t *testing.T) {
	c, err := Load(env(map[string]string{
		"APP_ENV": "production", "CUIT_HMAC_KEY": validKey, "PORT": "9000",
		"BCRA_TIMEOUT": "2s", "ALLOWED_ORIGINS": "https://a.example, https://b.example",
		"RATE_SITUACION_PER_MIN": "5", "CLIENT_IP_HEADER": "Fly-Client-IP",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != 9000 || c.BCRATimeout != 2*time.Second || c.SituacionPerMin != 5 || c.HMACKeyGenerated ||
		len(c.AllowedOrigins) != 2 || c.AllowedOrigins[1] != "https://b.example" || c.Addr() != ":9000" {
		t.Errorf("config = %+v", c)
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"producción sin clave", map[string]string{"APP_ENV": "production"}, "obligatoria en producción"},
		{"clave corta", map[string]string{"CUIT_HMAC_KEY": "c2hvcnQ="}, "al menos 32 bytes"},
		{"clave no base64", map[string]string{"CUIT_HMAC_KEY": "no es base64!"}, "base64"},
		{"duración inválida", map[string]string{"BCRA_TIMEOUT": "tres"}, "BCRA_TIMEOUT"},
		{"puerto inválido", map[string]string{"PORT": "abc"}, "PORT"},
		{"rate cero", map[string]string{"RATE_PLAN_PER_MIN": "0"}, "RATE_PLAN_PER_MIN"},
		{"entorno desconocido", map[string]string{"APP_ENV": "staging"}, "APP_ENV"},
		{"CORS abierto en producción", map[string]string{"APP_ENV": "production", "CUIT_HMAC_KEY": validKey, "ALLOWED_ORIGINS": "*"}, "ALLOWED_ORIGINS"},
		{"token de métricas corto", map[string]string{"METRICS_TOKEN": "corto"}, "METRICS_TOKEN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(env(tt.env))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want que mencione %q", err, tt.want)
			}
		})
	}
}

func TestMetricsExposure(t *testing.T) {
	tests := []struct {
		name       string
		env        map[string]string
		wantHidden bool
	}{
		{"desarrollo sin token: abierto", nil, false},
		{"producción sin token: oculto", map[string]string{"APP_ENV": "production", "CUIT_HMAC_KEY": validKey}, true},
		{"producción con token: protegido", map[string]string{"APP_ENV": "production", "CUIT_HMAC_KEY": validKey, "METRICS_TOKEN": strings.Repeat("x", 32)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Load(env(tt.env))
			if err != nil {
				t.Fatal(err)
			}
			if c.HideMetrics() != tt.wantHidden {
				t.Fatalf("HideMetrics() = %v, want %v", c.HideMetrics(), tt.wantHidden)
			}
		})
	}
}

func TestAllErrorsReportedAtOnce(t *testing.T) {
	_, err := Load(env(map[string]string{"PORT": "x", "BCRA_TIMEOUT": "y"}))
	if err == nil || !strings.Contains(err.Error(), "PORT") || !strings.Contains(err.Error(), "BCRA_TIMEOUT") {
		t.Fatalf("debería reportar los dos errores juntos: %v", err)
	}
}
