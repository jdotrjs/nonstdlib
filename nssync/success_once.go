package tsync

import "sync"

func NewSuccess[T any](fn func() (T, error)) func() (T, error) {
	so := &succeedOnce[T]{mu: &sync.Mutex{}}
	return func() (T, error) {
		return so.Do(fn)
	}
}

type succeedOnce[T any] struct {
	mu           *sync.Mutex
	value        T
	hasSucceeded bool
}

func (so *succeedOnce[T]) Do(fn func() (T, error)) (T, error) {
	so.mu.Lock()
	defer so.mu.Unlock()

	if so.hasSucceeded {
		return so.value, nil
	}

	res, err := fn()
	if err != nil {
		return res, err
	}
	so.hasSucceeded = true
	so.value = res
	return res, nil
}

func (so *succeedOnce[T]) Reset() {
	so.mu.Lock()
	defer so.mu.Unlock()
	so.hasSucceeded = false
	var zero T
	so.value = zero
}

// NewResettableSuccess is like NewSuccess but also returns a reset function that
// clears the cached value, causing the next call to re-execute the init function.
func NewResettableSuccess[T any](fn func() (T, error)) (func() (T, error), func()) {
	so := &succeedOnce[T]{mu: &sync.Mutex{}}
	get := func() (T, error) { return so.Do(fn) }
	reset := func() { so.Reset() }
	return get, reset
}
