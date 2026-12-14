// go:build nonstdlib_experimental

package tsync

import (
	"context"
	"errors"
	"sync"
)

// TODO[cleanup]: There *has* to be something like this out there but a quick
// sleep deprived search didn't turn anything up :shrug:
//
// TODO[nssync:feat]: WaitGroup comparable that supports concurrency width
//
// TODO[nssync:friction]: the awaitable interfaces are insufficient in many
// cases. I don't recall off hand _which_ but it's annoying and I also don't
// remember if I came up with a good solution when I initially hit it.

type CommonAwaitable interface {
	canAwait()
	Error() error
}

type ResultAwaitable[O any] interface {
	CommonAwaitable
	Result() O
	Await() (O, error)
}

type Awaitable[I any, O any] interface {
	CommonAwaitable
	ResultAwaitable[O]
}

type AwaitableZ[O any] = Awaitable[struct{}, O]

type a[I any, O any] struct {
	wg     *sync.WaitGroup
	result O
	err    error
}

type resolvedV[I any, O any] struct {
	result O
	err    error
}

func (r resolvedV[I, O]) canAwait()         {}
func (r resolvedV[I, O]) Error() error      { return r.err }
func (r resolvedV[I, O]) Await() (O, error) { return r.result, r.err }
func (r resolvedV[I, O]) Result() O {
	if r.err != nil {
		panic("Awaitable in error, no result")
	}
	return r.result
}

func AwaitableVz[O any](o O) AwaitableZ[O]             { return &resolvedV[struct{}, O]{result: o} }
func AwaitableV[I any, O any](o O) Awaitable[I, O]     { return &resolvedV[I, O]{result: o} }
func AwaitableEz[O any](e error) AwaitableZ[O]         { return &resolvedV[struct{}, O]{err: e} }
func AwaitableE[I any, O any](e error) Awaitable[I, O] { return &resolvedV[I, O]{err: e} }

func GoZ[O any](ctx context.Context, fn func(ctx context.Context) (O, error)) AwaitableZ[O] {
	return Go(ctx, struct{}{}, func(ctx context.Context, _ struct{}) (O, error) { return fn(ctx) })
}

func Go[I any, O any](ctx context.Context, inp I, fn func(ctx context.Context, inp I) (O, error)) Awaitable[I, O] {
	wg := &sync.WaitGroup{}
	awaitable := &a[I, O]{wg: wg}

	wg.Go(func() {
		res, err := fn(ctx, inp)
		awaitable.result = res
		awaitable.err = err
	})

	return awaitable
}

func (awt *a[I, O]) canAwait() {}

func (awt *a[I, O]) Result() O {
	o, err := awt.Await()
	if err != nil {
		panic("Awaitable in error, no result")
	}
	return o
}

func (awt *a[I, O]) Await() (O, error) {
	awt.wg.Wait()
	return awt.result, awt.err
}

func (awt *a[I, O]) Error() error {
	awt.wg.Wait()
	return awt.err
}

// Join takes a collection of awaitables and returns all non-failing results and
// a single error constructed by errors.Join across all failed calls.
func Join[O any](awaitables ...ResultAwaitable[O]) ([]O, error) {
	var err error
	out := []O{}

	for _, a := range awaitables {
		o, aErr := a.Await()
		if aErr != nil {
			err = errors.Join(err, aErr)
		} else {
			out = append(out, o)
		}
	}

	return out, err
}

func ErrorsT[I any, O any](awaitables ...Awaitable[I, O]) error {
	return errors.Join(ErrorsSlcT[I, O](awaitables...)...)
}

func ErrorsSlcT[I any, O any](awaitables ...Awaitable[I, O]) []error {
	ca := make([]CommonAwaitable, 0, len(awaitables))
	for _, a := range awaitables {
		ca = append(ca, a)
	}
	return ErrorsSlc(ca...)
}

func Errors(awaitables ...CommonAwaitable) error {
	return errors.Join(ErrorsSlc(awaitables...)...)
}

func ErrorsSlc(awaitables ...CommonAwaitable) []error {
	var err = make([]error, len(awaitables))
	for i, awt := range awaitables {
		err[i] = awt.Error()
	}
	return err
}

type agg struct {
	err error
}

func (a *agg) Error() error {
	return a.err
}

func Gated[T any](a *agg, fn func() (T, error)) (zT T, err error) {
	if err = a.Error(); err != nil {
		return
	}
	return fn()
}
