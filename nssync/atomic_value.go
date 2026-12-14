package tsync

import "sync/atomic"

// AtomicT provides an atomic load and store of a consistently typed value.
// The zero value is not usable; use NewAtomic to create a new AtomicT.
type AtomicT[T any] struct {
	v *atomic.Value
}

// NewAtomic creates a new AtomicT that can store values of type T.
func NewAtomic[T any]() *AtomicT[T] {
	return &AtomicT[T]{
		v: &atomic.Value{},
	}
}

// Load returns the value set by the most recent Store.
// It returns the zero value of T if there has been no call to Store for this AtomicT.
func (v *AtomicT[T]) Load() T {
	tAny := v.v.Load()
	if tAny == nil {
		var zT T
		return zT
	}
	return tAny.(T)
}

// Store sets the value of the AtomicT to newV.
func (v *AtomicT[T]) Store(newV T) {
	v.v.Store(newV)
}

// Swap stores new into AtomicT and returns the previous value.
// It returns the zero value of T if the AtomicT is empty.
func (v *AtomicT[T]) Swap(new T) (old T) {
	old, _ = v.SwapOK(new)
	return old
}

// SwapOK stores new into AtomicT and returns the previous value along with
// a boolean indicating whether a previous value existed.
// If hadPrevious is false, old will be the zero value of T.
func (v *AtomicT[T]) SwapOK(new T) (old T, hadPrevious bool) {
	oldAny := v.v.Swap(new)
	if oldAny == nil {
		var zT T
		return zT, false
	}
	return oldAny.(T), true
}

// CompareAndSwap executes the compare-and-swap operation for the AtomicT.
// It compares the current value with old, and if they are equal, stores new.
func (v *AtomicT[T]) CompareAndSwap(old, new T) (swapped bool) {
	return v.v.CompareAndSwap(old, new)
}
