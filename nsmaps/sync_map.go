package nsmaps

import "sync"

// NewSync creates a new type-safe sync.Map. All functions behave as sync.Map
// doc with a layer of type assertion on top.
func NewSync[K comparable, V any]() *SyncMap[K, V] {
	return &SyncMap[K, V]{&sync.Map{}}
}

type SyncMap[K comparable, V any] struct {
	syncMap *sync.Map
}

// Load returns the value stored in the map for a key, or nil if no
// value is present.
// The ok result indicates whether value was found in the map.
func (sm *SyncMap[K, V]) Load(k K) (V, bool) {
	vAny, ok := sm.syncMap.Load(k)
	if !ok {
		var emptyV V
		return emptyV, false
	}
	return vAny.(V), ok
}

// Store sets the value for a key.
func (sm *SyncMap[K, V]) Store(key K, value V) {
	sm.syncMap.Store(key, value)
}

// Clear deletes all the entries, resulting in an empty Map.
func (sm *SyncMap[K, V]) Clear() {
	sm.syncMap.Clear()
}

// LoadOrStore returns the existing value for the key if present.
// Otherwise, it stores and returns the given value.
// The loaded result is true if the value was loaded, false if stored.
func (sm *SyncMap[K, V]) LoadOrStore(k K, v V) (V, bool) {
	vAny, ok := sm.syncMap.LoadOrStore(k, v)
	if !ok {
		var emptyV V
		return emptyV, false
	}
	return vAny.(V), ok
}

// LoadAndDelete deletes the value for a key, returning the previous value if any.
// The loaded result reports whether the key was present.
func (sm *SyncMap[K, V]) LoadAndDelete(k K) (V, bool) {
	vAny, ok := sm.syncMap.LoadAndDelete(k)
	if !ok {
		var emptyV V
		return emptyV, false
	}
	return vAny.(V), ok
}

// Delete deletes the value for a key.
func (sm *SyncMap[K, V]) Delete(k K) {
	sm.syncMap.Delete(k)
}

// Swap swaps the value for a key and returns the previous value if any.
// The loaded result reports whether the key was present.
func (sm *SyncMap[K, V]) Swap(k K, v V) (V, bool) {
	vAny, ok := sm.syncMap.Swap(k, v)
	if !ok {
		var emptyV V
		return emptyV, false
	}
	return vAny.(V), ok
}

// CompareAndSwap swaps the old and new values for key
// if the value stored in the map is equal to old.
// The old value must be of a comparable type.
func (sm *SyncMap[K, V]) CompareAndSwap(k K, old, new V) bool {
	return sm.syncMap.CompareAndSwap(k, old, new)
}

// CompareAndDelete deletes the entry for key if its value is equal to old.
// The old value must be of a comparable type.
//
// If there is no current value for key in the map, CompareAndDelete
// returns false (even if the old value is the nil interface value).
func (sm *SyncMap[K, V]) CompareAndDelete(k K, old V) bool {
	return sm.syncMap.CompareAndDelete(k, old)
}

// Range calls f sequentially for each key and value present in the map.
// If f returns false, range stops the iteration.
//
// Range does not necessarily correspond to any consistent snapshot of the Map's
// contents: no key will be visited more than once, but if the value for any key
// is stored or deleted concurrently (including by f), Range may reflect any
// mapping for that key from any point during the Range call. Range does not
// block other methods on the receiver; even f itself may call any method on m.
//
// Range may be O(N) with the number of elements in the map even if f returns
// false after a constant number of calls.
func (sm *SyncMap[K, V]) Range(f func(k K, v V) bool) {
	sm.syncMap.Range(func(k, v any) bool {
		return f(k.(K), v.(V))
	})
}

// Convert the sync map into a simple map[K]V; has same assurances as Range.
func (sm *SyncMap[K, V]) ToMap() map[K]V {
	m := map[K]V{}
	for k, v := range sm.Range {
		m[k] = v
	}
	return m
}
