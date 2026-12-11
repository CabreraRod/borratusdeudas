// Package privacy convierte identificadores personales en claves opacas.
//
// El CUIT en claro solo vive en memoria durante el request. Para todo lo que
// persiste más que eso (claves de cache, métricas, logs de depuración) se usa
// HMAC-SHA256 con un secreto del servidor: sin el secreto no se puede
// recalcular, y como el espacio de CUITs es chico (~10^10), un hash sin
// secreto (SHA-256 pelado) se revertiría por fuerza bruta en minutos.
package privacy

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
)

// MinKeyBytes: el secreto tiene que tener al menos 256 bits.
const MinKeyBytes = 32

var ErrShortKey = errors.New("privacy: la clave HMAC debe tener al menos 32 bytes")

type Hasher struct {
	key []byte
}

func NewHasher(key []byte) (*Hasher, error) {
	if len(key) < MinKeyBytes {
		return nil, ErrShortKey
	}
	return &Hasher{key: append([]byte(nil), key...)}, nil
}

// Key devuelve 32 caracteres hex (128 bits del HMAC): de sobra para no
// colisionar entre CUITs y corto para usar como clave de cache.
func (h *Hasher) Key(c cuit.CUIT) string {
	m := hmac.New(sha256.New, h.key)
	m.Write([]byte(c.Digits()))
	return hex.EncodeToString(m.Sum(nil)[:16])
}
