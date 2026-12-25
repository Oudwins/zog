// Package weakmap provides a map that does not keep its keys alive. When a key is garbage collected, its entry is removed.
package weakmap

import (
	"runtime"
	"sync"
	"weak"
)

// Ref is a key for a Map. It hides the type of the pointer it was made from, so one Map can hold keys of different types.
// A Ref keeps its pointer alive. A Map does not hold on to the Refs passed to it.
type Ref interface {
	// Pointer returns the pointer the Ref was made from.
	Pointer() any
	// key returns a weak pointer. Refs made from the same pointer return equal keys.
	key() any
	// onCollect calls f with key once the pointer is garbage collected.
	onCollect(f func(key any)) runtime.Cleanup
}

type ref[T any] struct{ ptr *T }

func NewRef[T any](ptr *T) Ref {
	return ref[T]{ptr}
}

func (r ref[T]) Pointer() any { return r.ptr }

func (r ref[T]) key() any { return weak.Make(r.ptr) }

func (r ref[T]) onCollect(f func(key any)) runtime.Cleanup {
	return runtime.AddCleanup(r.ptr, f, r.key())
}

// Map is safe for concurrent use and its zero value is ready to use. Values are held strongly, so a value that references
// its own key keeps that key alive.
type Map[V any] struct {
	mu      sync.RWMutex
	entries map[any]entry[V]
	self    *handle[V]
}

type entry[V any] struct {
	value   V
	cleanup runtime.Cleanup
}

// handle is a heap allocated pointer back to its Map. Cleanups hold it weakly, because Go 1.24 cannot make weak pointers
// to a Map stored in a package level variable.
type handle[V any] struct{ m *Map[V] }

func (m *Map[V]) Get(r Ref) (V, bool) {
	// Without this r could be collected, and its entry removed, before the lookup.
	defer runtime.KeepAlive(r)
	m.mu.RLock()
	defer m.mu.RUnlock()
	e, ok := m.entries[r.key()]
	return e.value, ok
}

func (m *Map[V]) Set(r Ref, value V) {
	key := r.key()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.entries == nil {
		m.entries = map[any]entry[V]{}
		m.self = &handle[V]{m}
	}
	e, ok := m.entries[key]
	if !ok {
		e.cleanup = r.onCollect(collector(m.self))
	}
	e.value = value
	m.entries[key] = e
}

func (m *Map[V]) Delete(r Ref) {
	key := r.key()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries[key].cleanup.Stop()
	delete(m.entries, key)
}

func (m *Map[V]) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.entries {
		e.cleanup.Stop()
	}
	clear(m.entries)
}

// collector returns a cleanup that removes a collected key from the Map. The runtime holds the cleanup until the key is
// collected, so it must not hold the Map strongly: that would keep a dropped Map, and everything it references, alive.
func collector[V any](self *handle[V]) func(key any) {
	h := weak.Make(self)
	return func(key any) {
		if self := h.Value(); self != nil {
			self.m.mu.Lock()
			defer self.m.mu.Unlock()
			delete(self.m.entries, key)
		}
	}
}
