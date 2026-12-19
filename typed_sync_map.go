package provider

import "sync"

type typedSyncMap[K comparable, V any] struct {
	entries sync.Map
}

func (m *typedSyncMap[K, V]) Load(key K) (V, bool) {
	v, ok := m.entries.Load(key)
	return typedValue[V](v), ok
}

func (m *typedSyncMap[K, V]) LoadOrStore(key K, value V) (actual V, loaded bool) {
	v, loaded := m.entries.LoadOrStore(key, value)
	return typedValue[V](v), loaded
}

func (m *typedSyncMap[K, V]) Range(f func(key K, value V) bool) {
	m.entries.Range(func(k, v any) bool {
		return f(typedValue[K](k), typedValue[V](v))
	})
}

func (m *typedSyncMap[K, V]) Clear() {
	m.entries.Clear()
}

// Comma-ok form: a stored nil interface comes back as an untyped nil, on which a plain assertion panics.
func typedValue[V any](v any) V {
	if typed, ok := v.(V); ok {
		return typed
	}
	var zero V
	return zero
}
