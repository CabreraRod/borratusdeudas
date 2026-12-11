package bcra

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
)

// fakeBCRA es un servidor httptest programable: cada request a un endpoint
// llama a script con el número de intento (1, 2, ...) para ese endpoint.
type fakeBCRA struct {
	t      *testing.T
	srv    *httptest.Server
	mu     sync.Mutex
	hits   map[string]int
	script func(w http.ResponseWriter, r *http.Request, op string, hit int)
}

func newFake(t *testing.T, script func(w http.ResponseWriter, r *http.Request, op string, hit int)) *fakeBCRA {
	t.Helper()
	f := &fakeBCRA{t: t, hits: map[string]int{}, script: script}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeBCRA) serve(w http.ResponseWriter, r *http.Request) {
	op, _ := splitPath(r.URL.Path)
	f.mu.Lock()
	f.hits[op]++
	hit := f.hits[op]
	f.mu.Unlock()
	f.script(w, r, op, hit)
}

func (f *fakeBCRA) Hits(op string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hits[op]
}

// client devuelve un Client sin capas, apuntado al fake.
func (f *fakeBCRA) client(timeout time.Duration) *Client {
	return NewClient(Config{BaseURL: f.srv.URL, Timeout: timeout})
}

// splitPath: "/Deudas/Historicas/30546689979" -> ("Historicas", "30546689979").
func splitPath(p string) (op, id string) {
	rest := strings.TrimPrefix(p, "/Deudas/")
	if before, after, ok := strings.Cut(rest, "/"); ok {
		return before, after
	}
	return opDeudas, rest
}

// serveFixtureDir responde con <dir>/<op>.json, como la API real.
func serveFixtureDir(t *testing.T, dir string) func(http.ResponseWriter, *http.Request, string, int) {
	return func(w http.ResponseWriter, r *http.Request, op string, _ int) {
		writeFixture(t, w, filepath.Join(dir, op+".json"))
	}
}

func writeFixture(t *testing.T, w http.ResponseWriter, rel string) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", rel))
	if err != nil {
		t.Errorf("fixture: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// La API real usa el mismo código en el header y en el body.
	status := http.StatusOK
	switch {
	case strings.Contains(string(body), `"status":404`):
		status = http.StatusNotFound
	case strings.Contains(string(body), `"status":400`):
		status = http.StatusBadRequest
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

const body500 = `{"status":500,"errorMessages":["Se produjo un error al ejecutar la acción."]}`

func writeStatus(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(body))
}

func mustCUIT(t *testing.T, s string) cuit.CUIT {
	t.Helper()
	c, err := cuit.Parse(s)
	if err != nil {
		t.Fatalf("cuit.Parse(%q): %v", s, err)
	}
	return c
}

// CUITs usados en los tests.
const (
	cuitYPF      = "30546689979"
	cuitMetalfor = "30646167775"
	cuitPersona  = "20123456786" // ficticio, fixtures sintéticos
)
