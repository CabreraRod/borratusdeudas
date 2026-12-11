// Package cache define la interfaz de cache y una implementación en memoria.
//
// La interfaz trabaja con []byte para que una implementación en Redis sea
// directa. La cache no decide qué es "fresco": guarda cuándo se escribió cada
// entrada y la conserva durante su retención. Quien la usa decide si sirve
// el dato como fresco o como vencido (modo degradado, stale-while-error).
package cache

import (
	"container/list"
	"context"
	"sync"
	"time"
)

type Entry struct {
	Value    []byte
	StoredAt time.Time
}

type Cache interface {
	// Get devuelve ok=false si no está o si pasó su retención.
	Get(ctx context.Context, key string) (e Entry, ok bool, err error)
	// Set guarda value; la entrada se descarta pasada la retención.
	Set(ctx context.Context, key string, value []byte, retention time.Duration) error
}

// Memory es una cache LRU acotada en cantidad de entradas, segura para uso
// concurrente. Vive en el proceso: se pierde al reiniciar, a propósito
// (cero persistencia de datos de usuarios en disco).
type Memory struct {
	mu    sync.Mutex
	max   int
	ll    *list.List // frente = usado más recientemente
	items map[string]*list.Element
	now   func() time.Time
}

type item struct {
	key       string
	entry     Entry
	expiresAt time.Time
}

var _ Cache = (*Memory)(nil)

// NewMemory crea una cache de hasta maxEntries entradas.
func NewMemory(maxEntries int, now func() time.Time) *Memory {
	if maxEntries <= 0 {
		maxEntries = 10_000
	}
	if now == nil {
		now = time.Now
	}
	return &Memory{max: maxEntries, ll: list.New(), items: map[string]*list.Element{}, now: now}
}

func (m *Memory) Get(_ context.Context, key string) (Entry, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	el, ok := m.items[key]
	if !ok {
		return Entry{}, false, nil
	}
	it := el.Value.(*item)
	if !m.now().Before(it.expiresAt) {
		m.remove(el)
		return Entry{}, false, nil
	}
	m.ll.MoveToFront(el)
	return Entry{Value: append([]byte(nil), it.entry.Value...), StoredAt: it.entry.StoredAt}, true, nil
}

func (m *Memory) Set(_ context.Context, key string, value []byte, retention time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	it := &item{
		key:       key,
		entry:     Entry{Value: append([]byte(nil), value...), StoredAt: now},
		expiresAt: now.Add(retention),
	}
	if el, ok := m.items[key]; ok {
		el.Value = it
		m.ll.MoveToFront(el)
		return nil
	}
	m.items[key] = m.ll.PushFront(it)
	for m.ll.Len() > m.max {
		m.remove(m.ll.Back())
	}
	return nil
}

// Len devuelve la cantidad de entradas (incluidas las vencidas aún no barridas).
func (m *Memory) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ll.Len()
}

func (m *Memory) remove(el *list.Element) {
	m.ll.Remove(el)
	delete(m.items, el.Value.(*item).key)
}
