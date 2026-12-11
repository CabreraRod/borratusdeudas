package cache

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func TestMemoryRetention(t *testing.T) {
	ctx := context.Background()
	clk := &clock{t: time.Unix(1000, 0)}
	m := NewMemory(10, clk.now)

	if err := m.Set(ctx, "k", []byte("v"), time.Hour); err != nil {
		t.Fatal(err)
	}
	e, ok, _ := m.Get(ctx, "k")
	if !ok || string(e.Value) != "v" || !e.StoredAt.Equal(time.Unix(1000, 0)) {
		t.Fatalf("Get = %+v %v", e, ok)
	}
	clk.add(59 * time.Minute)
	if _, ok, _ := m.Get(ctx, "k"); !ok {
		t.Fatal("se borró antes de la retención")
	}
	clk.add(time.Minute)
	if _, ok, _ := m.Get(ctx, "k"); ok {
		t.Fatal("sigue después de la retención")
	}
	if m.Len() != 0 {
		t.Error("la entrada vencida no se barrió")
	}
}

func TestMemoryLRU(t *testing.T) {
	ctx := context.Background()
	m := NewMemory(2, nil)
	_ = m.Set(ctx, "a", []byte("1"), time.Hour)
	_ = m.Set(ctx, "b", []byte("2"), time.Hour)
	_, _, _ = m.Get(ctx, "a") // a pasa a ser la más reciente
	_ = m.Set(ctx, "c", []byte("3"), time.Hour)
	if _, ok, _ := m.Get(ctx, "b"); ok {
		t.Error("debería haberse descartado b (la menos usada)")
	}
	for _, k := range []string{"a", "c"} {
		if _, ok, _ := m.Get(ctx, k); !ok {
			t.Errorf("falta %s", k)
		}
	}
}

func TestMemoryOverwriteAndIsolation(t *testing.T) {
	ctx := context.Background()
	m := NewMemory(2, nil)
	buf := []byte("uno")
	_ = m.Set(ctx, "k", buf, time.Hour)
	buf[0] = 'X'
	e, _, _ := m.Get(ctx, "k")
	if string(e.Value) != "uno" {
		t.Fatal("la cache comparte memoria con quien llamó a Set")
	}
	e.Value[0] = 'Y'
	_ = m.Set(ctx, "k", []byte("dos"), time.Hour)
	e, _, _ = m.Get(ctx, "k")
	if string(e.Value) != "dos" || m.Len() != 1 {
		t.Fatalf("overwrite: %q len %d", e.Value, m.Len())
	}
}

func TestMemoryConcurrent(t *testing.T) {
	ctx := context.Background()
	m := NewMemory(50, nil)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 500 {
				k := fmt.Sprintf("k%d", (g*i)%80)
				_ = m.Set(ctx, k, []byte(k), time.Minute)
				_, _, _ = m.Get(ctx, k)
			}
		})
	}
	wg.Wait()
	if m.Len() > 50 {
		t.Fatalf("Len = %d > max", m.Len())
	}
}
