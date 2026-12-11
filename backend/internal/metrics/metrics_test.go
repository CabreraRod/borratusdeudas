package metrics

import (
	"context"
	"errors"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/CabreraRod/borratusdeudas/backend/internal/bcra"
)

func TestErrorKind(t *testing.T) {
	tests := map[string]error{
		"circuit_open":     &bcra.Error{Kind: bcra.KindCircuitOpen},
		"rate_limited":     &bcra.Error{Kind: bcra.KindUnavailable, StatusCode: 429},
		"server_error":     &bcra.Error{Kind: bcra.KindUnavailable, StatusCode: 503},
		"bad_request":      &bcra.Error{Kind: bcra.KindBadRequest, StatusCode: 400},
		"invalid_response": &bcra.Error{Kind: bcra.KindInvalidResponse},
		"unavailable":      &bcra.Error{Kind: bcra.KindUnavailable},
		"other":            context.Canceled,
	}
	for want, err := range tests {
		if got := errorKind(err); got != want {
			t.Errorf("errorKind(%v) = %q, want %q", err, got, want)
		}
	}
	if errorKind(errors.Join(errors.New("x"), &bcra.Error{Kind: bcra.KindCircuitOpen})) != "circuit_open" {
		t.Error("no reconoce errores envueltos")
	}
}

func TestObserverAndBreaker(t *testing.T) {
	m := New()
	m.CacheResult("hit")
	m.CacheResult("hit")
	m.BCRAError(&bcra.Error{Kind: bcra.KindUnavailable, StatusCode: 500})
	m.OnBreakerChange(bcra.StateClosed, bcra.StateOpen)

	if v := testutil.ToFloat64(m.CacheResults.WithLabelValues("hit")); v != 2 {
		t.Errorf("hits = %v", v)
	}
	if v := testutil.ToFloat64(m.BCRAErrors.WithLabelValues("server_error")); v != 1 {
		t.Errorf("server_error = %v", v)
	}
	if v := testutil.ToFloat64(m.CircuitState); v != 1 {
		t.Errorf("circuit state = %v, want 1 (open)", v)
	}
}
