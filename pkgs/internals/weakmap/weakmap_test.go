package weakmap

import (
	"runtime"
	"sync"
	"testing"
	"time"
	"weak"

	"github.com/stretchr/testify/require"
)

type object struct{ name string }
type other struct{ name string }

func (m *Map[V]) len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.entries)
}

func eventually(t *testing.T, condition func() bool) {
	t.Helper()
	require.Eventually(t, func() bool {
		runtime.GC()
		return condition()
	}, 5*time.Second, 10*time.Millisecond)
}

func TestRefPointer(t *testing.T) {
	o := &object{"a"}
	require.Same(t, o, NewRef(o).Pointer())
}

func TestMap(t *testing.T) {
	var m Map[int]
	a, b, c := &object{"same"}, &object{"same"}, &other{"same"}

	_, ok := m.Get(NewRef(a))
	require.False(t, ok)
	m.Delete(NewRef(a))
	m.Clear()

	m.Set(NewRef(a), 1)
	m.Set(NewRef(b), 2)
	m.Set(NewRef(c), 3)
	m.Set(NewRef(a), 4)
	require.Equal(t, 3, m.len())
	for r, want := range map[Ref]int{NewRef(a): 4, NewRef(b): 2, NewRef(c): 3} {
		got, ok := m.Get(r)
		require.True(t, ok)
		require.Equal(t, want, got)
	}

	m.Delete(NewRef(a))
	_, ok = m.Get(NewRef(a))
	require.False(t, ok)
	require.Equal(t, 2, m.len())

	m.Clear()
	require.Equal(t, 0, m.len())

	m.Set(NewRef(a), 5)
	got, ok := m.Get(NewRef(a))
	require.True(t, ok)
	require.Equal(t, 5, got)
}

func TestMapRemovesCollectedKeys(t *testing.T) {
	var m Map[string]
	kept, collected := &object{"kept"}, &object{"collected"}
	m.Set(NewRef(kept), "kept")
	m.Set(NewRef(collected), "collected")
	require.Equal(t, 2, m.len())
	runtime.KeepAlive(collected)

	eventually(t, func() bool { return m.len() == 1 })
	got, _ := m.Get(NewRef(kept))
	require.Equal(t, "kept", got)
}

func TestMapRemovesCollectedKeysAfterClear(t *testing.T) {
	var m Map[int]
	o := &object{"a"}
	m.Set(NewRef(o), 1)
	m.Clear()
	m.Set(NewRef(o), 2)
	require.Equal(t, 1, m.len())
	runtime.KeepAlive(o)

	eventually(t, func() bool { return m.len() == 0 })
}

func TestDroppedMapCanBeCollected(t *testing.T) {
	m, key := func() (weak.Pointer[Map[*object]], weak.Pointer[object]) {
		m := &Map[*object]{}
		o := &object{"a"}
		m.Set(NewRef(o), o) // the value keeps its own key alive for as long as the map is
		return weak.Make(m), weak.Make(o)
	}()
	eventually(t, func() bool { return m.Value() == nil && key.Value() == nil })
}

var packageLevelMap Map[int]

func TestPackageLevelMap(t *testing.T) {
	o := &object{"a"}
	packageLevelMap.Set(NewRef(o), 1)
	require.Equal(t, 1, packageLevelMap.len())
	runtime.KeepAlive(o)

	eventually(t, func() bool { return packageLevelMap.len() == 0 })
}

func TestMapConcurrentUse(t *testing.T) {
	var m Map[int]
	shared := &object{"shared"}
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Set(NewRef(shared), i)
			m.Set(NewRef(&object{"temporary"}), i)
			m.Get(NewRef(shared))
			m.Delete(NewRef(&object{"missing"}))
			runtime.GC()
		}()
	}
	wg.Wait()
	_, ok := m.Get(NewRef(shared))
	require.True(t, ok)
}
