package privacy

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
)

func TestHasher(t *testing.T) {
	keyA := bytes.Repeat([]byte("a"), 32)
	keyB := bytes.Repeat([]byte("b"), 32)
	c1, _ := cuit.Parse("20123456786")
	c2, _ := cuit.Parse("30546689979")

	ha, err := NewHasher(keyA)
	if err != nil {
		t.Fatal(err)
	}
	hb, _ := NewHasher(keyB)

	if k1, k2 := ha.Key(c1), ha.Key(c1); k1 != k2 {
		t.Error("no es determinista")
	}
	if ha.Key(c1) == ha.Key(c2) {
		t.Error("dos CUITs distintos dieron la misma clave")
	}
	if ha.Key(c1) == hb.Key(c1) {
		t.Error("la clave no depende del secreto")
	}
	if k := ha.Key(c1); len(k) != 32 || strings.Contains(k, c1.Digits()) {
		t.Errorf("clave %q: largo o contenido inesperado", k)
	}
}

func TestShortKeyRejected(t *testing.T) {
	if _, err := NewHasher(make([]byte, 31)); !errors.Is(err, ErrShortKey) {
		t.Fatalf("err = %v, want ErrShortKey", err)
	}
}

func TestKeyIsCopied(t *testing.T) {
	key := bytes.Repeat([]byte("k"), 32)
	h, _ := NewHasher(key)
	c, _ := cuit.Parse("20123456786")
	before := h.Key(c)
	key[0] = 'x'
	if h.Key(c) != before {
		t.Error("modificar el slice original cambió el hasher")
	}
}
