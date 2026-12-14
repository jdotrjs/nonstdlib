// go:build nonstdlib_experimental

package tsync

import (
	"context"
	"errors"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	assert "gotest.tools/v3/assert"
)

func TestGoReturnsResult(t *testing.T) {
	ctx := context.Background()
	awt := Go(ctx, 21, func(ctx context.Context, i int) (int, error) {
		return i * 2, nil
	})

	res, err := awt.Await()
	assert.NilError(t, err)
	assert.Equal(t, res, 42)
}

func TestGoReturnsError(t *testing.T) {
	wantErr := errors.New("boom")
	awt := Go(context.Background(), "x", func(ctx context.Context, s string) (string, error) {
		return "", wantErr
	})

	res, err := awt.Await()
	assert.Equal(t, res, "")
	assert.ErrorIs(t, err, wantErr)
}

func TestGoPassesInputAndContext(t *testing.T) {
	type key struct{}
	ctx := context.WithValue(context.Background(), key{}, "ctx-val")

	awt := Go(ctx, "input", func(ctx context.Context, in string) (string, error) {
		v, _ := ctx.Value(key{}).(string)
		return in + ":" + v, nil
	})

	res, err := awt.Await()
	assert.NilError(t, err)
	assert.Equal(t, res, "input:ctx-val")
}

func TestAwaitBlocksUntilDone(t *testing.T) {
	var ran atomic.Bool
	awt := Go(context.Background(), 0, func(ctx context.Context, _ int) (int, error) {
		time.Sleep(50 * time.Millisecond)
		ran.Store(true)
		return 7, nil
	})

	assert.Assert(t, !ran.Load(), "fn should not have finished before Await")
	res, err := awt.Await()
	assert.NilError(t, err)
	assert.Equal(t, res, 7)
	assert.Assert(t, ran.Load(), "fn should have completed by the time Await returns")
}

func TestAwaitIsIdempotent(t *testing.T) {
	var calls atomic.Int32
	awt := Go(context.Background(), 0, func(ctx context.Context, _ int) (int, error) {
		calls.Add(1)
		return 99, nil
	})

	r1, e1 := awt.Await()
	r2, e2 := awt.Await()
	assert.NilError(t, e1)
	assert.NilError(t, e2)
	assert.Equal(t, r1, 99)
	assert.Equal(t, r2, 99)
	assert.Equal(t, calls.Load(), int32(1))
}

func TestErrorBlocksUntilDone(t *testing.T) {
	wantErr := errors.New("late error")
	awt := Go(context.Background(), 0, func(ctx context.Context, _ int) (int, error) {
		time.Sleep(20 * time.Millisecond)
		return 0, wantErr
	})

	err := awt.Error()
	assert.ErrorIs(t, err, wantErr)
}

func TestErrorMatchesAwait(t *testing.T) {
	awt := Go(context.Background(), 0, func(ctx context.Context, _ int) (int, error) {
		return 1, nil
	})

	assert.NilError(t, awt.Error())
	r, err := awt.Await()
	assert.NilError(t, err)
	assert.Equal(t, r, 1)
}

func TestGoConcurrentExecution(t *testing.T) {
	start := time.Now()
	mkSleeper := func(d time.Duration) Awaitable[time.Duration, time.Duration] {
		return Go(context.Background(), d, func(ctx context.Context, d time.Duration) (time.Duration, error) {
			time.Sleep(d)
			return d, nil
		})
	}

	a1 := mkSleeper(60 * time.Millisecond)
	a2 := mkSleeper(60 * time.Millisecond)
	a3 := mkSleeper(60 * time.Millisecond)

	_, _ = a1.Await()
	_, _ = a2.Await()
	_, _ = a3.Await()

	elapsed := time.Since(start)
	// Three 60ms sleeps run concurrently should finish well under 180ms.
	assert.Assert(t, elapsed < 150*time.Millisecond, "expected concurrent execution; took %s", elapsed)
}

func TestGoZReturnsResult(t *testing.T) {
	awt := GoZ(context.Background(), func(ctx context.Context) (int, error) {
		return 123, nil
	})

	res, err := awt.Await()
	assert.NilError(t, err)
	assert.Equal(t, res, 123)
}

func TestGoZReturnsError(t *testing.T) {
	wantErr := errors.New("goz boom")
	awt := GoZ(context.Background(), func(ctx context.Context) (string, error) {
		return "", wantErr
	})

	res, err := awt.Await()
	assert.Equal(t, res, "")
	assert.ErrorIs(t, err, wantErr)
}

func TestGoZPassesContext(t *testing.T) {
	type key struct{}
	ctx := context.WithValue(context.Background(), key{}, "goz-ctx")

	awt := GoZ(ctx, func(ctx context.Context) (string, error) {
		v, _ := ctx.Value(key{}).(string)
		return v, nil
	})

	res, err := awt.Await()
	assert.NilError(t, err)
	assert.Equal(t, res, "goz-ctx")
}

func TestGoZInputTypeIsEmptyStruct(t *testing.T) {
	// GoZ's awaitable should satisfy Awaitable[struct{}, O] — verify by
	// assigning to that exact interface type.
	var awt Awaitable[struct{}, int] = GoZ(context.Background(), func(ctx context.Context) (int, error) {
		return 5, nil
	})
	res, err := awt.Await()
	assert.NilError(t, err)
	assert.Equal(t, res, 5)
}

func TestGoZComposesWithJoin(t *testing.T) {
	wantErr := errors.New("goz join err")
	a1 := GoZ(context.Background(), func(ctx context.Context) (int, error) { return 1, nil })
	a2 := GoZ(context.Background(), func(ctx context.Context) (string, error) { return "", wantErr })

	err := Errors(a1, a2)
	assert.ErrorIs(t, err, wantErr)
}

func TestJoinNoErrors(t *testing.T) {
	a1 := Go(context.Background(), 1, func(ctx context.Context, i int) (int, error) { return i, nil })
	a2 := Go(context.Background(), 2, func(ctx context.Context, i int) (string, error) {
		return strconv.Itoa(i), nil
	})

	err := Errors(a1, a2)
	assert.NilError(t, err)
}

func TestJoinCollectsAllErrors(t *testing.T) {
	err1 := errors.New("err one")
	err2 := errors.New("err two")

	a1 := Go(context.Background(), 0, func(ctx context.Context, _ int) (int, error) { return 0, err1 })
	a2 := Go(context.Background(), 0, func(ctx context.Context, _ int) (int, error) { return 0, nil })
	a3 := Go(context.Background(), 0, func(ctx context.Context, _ int) (string, error) { return "", err2 })

	err := Errors(a1, a2, a3)
	assert.ErrorIs(t, err, err1)
	assert.ErrorIs(t, err, err2)
}

func TestJoinEmpty(t *testing.T) {
	err := Errors()
	assert.NilError(t, err)
}

func TestJoinSlcPreservesOrder(t *testing.T) {
	err0 := errors.New("zero")
	err2 := errors.New("two")

	a0 := Go(context.Background(), 0, func(ctx context.Context, _ int) (int, error) { return 0, err0 })
	a1 := Go(context.Background(), 0, func(ctx context.Context, _ int) (int, error) { return 1, nil })
	a2 := Go(context.Background(), 0, func(ctx context.Context, _ int) (int, error) { return 0, err2 })

	errs := ErrorsSlc(a0, a1, a2)
	assert.Equal(t, len(errs), 3)
	assert.ErrorIs(t, errs[0], err0)
	assert.NilError(t, errs[1])
	assert.ErrorIs(t, errs[2], err2)
}

func TestJoinSlcEmpty(t *testing.T) {
	errs := ErrorsSlc()
	assert.Assert(t, errs != nil)
	assert.Equal(t, len(errs), 0)
}

func TestJoinSlcWaitsForAll(t *testing.T) {
	var done atomic.Int32
	mk := func(d time.Duration) Awaitable[time.Duration, int] {
		return Go(context.Background(), d, func(ctx context.Context, d time.Duration) (int, error) {
			time.Sleep(d)
			done.Add(1)
			return 0, nil
		})
	}

	a1 := mk(10 * time.Millisecond)
	a2 := mk(30 * time.Millisecond)
	a3 := mk(50 * time.Millisecond)

	errs := ErrorsSlc(a1, a2, a3)
	assert.Equal(t, len(errs), 3)
	assert.Equal(t, done.Load(), int32(3), "JoinSlc must wait for every awaitable")
}

func TestAwaitableHeterogeneousTypesViaCommon(t *testing.T) {
	aInt := Go(context.Background(), 0, func(ctx context.Context, _ int) (int, error) { return 1, nil })
	aStr := Go(context.Background(), "", func(ctx context.Context, _ string) (string, error) { return "x", nil })
	aErr := Go(context.Background(), 0, func(ctx context.Context, _ int) (float64, error) {
		return 0, errors.New("nope")
	})

	// Common interface lets us mix concrete I/O types in the same slice.
	all := []CommonAwaitable{aInt, aStr, aErr}
	errs := ErrorsSlc(all...)
	assert.Equal(t, len(errs), 3)
	assert.NilError(t, errs[0])
	assert.NilError(t, errs[1])
	assert.Error(t, errs[2], "nope")
}
