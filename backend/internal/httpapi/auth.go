package httpapi

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

// requireBearer protege un handler interno (hoy, /metrics) con un token fijo.
// Con token vacío no protege nada: es el modo de desarrollo.
//
// Se comparan los hashes y no los tokens, para que el tiempo de respuesta no
// dependa ni del contenido ni del largo del token correcto.
func requireBearer(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		sum := sha256.Sum256([]byte(got))
		if !ok || subtle.ConstantTimeCompare(sum[:], want[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="metrics"`)
			writeError(w, http.StatusUnauthorized, "no_autorizado", "Hace falta un token para ver esto.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
