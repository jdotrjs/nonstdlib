package must

import (
	"fmt"
)

func Must0(err error) {
	if err != nil {
		panic(fmt.Sprintf("%+v", err))
	}
}

type MustFallback[T any] struct {
	T     T
	Valid bool
}

func (mf MustFallback[T]) Get(other T) T {
	if mf.Valid {
		return mf.T
	}
	return other
}

func (mf MustFallback[T]) Fn(fn func() T) T {
	if mf.Valid {
		return mf.T
	}
	return fn()
}

func Fallback[T any](t T, err error) MustFallback[T] {
	return MustFallback[T]{T: t, Valid: err == nil}
}

func Must[T any](t T, err error) T {
	return MustMsg(t, err)("")
}

func Ignore[T any](t T, err error) error {
	return err
}

func Must2[T any, U any](t T, u U, err error) (T, U) {
	if err != nil {
		panic(err)
	}
	return t, u
}

func MustMsg[T any](t T, err error) func(string) T {
	return func(msg string) T {
		if err == nil {
			return t
		}

		if msg == "" {
			panic(err)
		} else {
			panic(fmt.Sprintf("%s: %s", msg, err))
		}
	}
}
