package ctxkey

import (
	"context"
	"fmt"

	"github.com/jdotrjs/nonstdlib/nstabwriter"
)

type TypedKey[T any] struct {
	string
}

type IsTypedKey interface {
	Name() string

	isTypedKey()
}

func (_ TypedKey[T]) isTypedKey()   {}
func (tk TypedKey[T]) Name() string { return tk.string }

// TODO[ctxkey:feat]: we should probably register names somehow creating a new
// key to ensure that we don't collide; either that expand the type to T, K so
// that we can make the keytype not just a TypedKey[T]
func New[T any](name string) TypedKey[T] {
	return TypedKey[T]{name}
}

func Print(ctx context.Context, tk ...IsTypedKey) {
	ttw := nstabwriter.Default()
	fmt.Fprintf(ttw, "Key\tStored\n")
	for _, k := range tk {
		fmt.Fprintf(ttw, "%v\t%v\n", k.Name(), ctx.Value(k))
	}
	ttw.Flush()
}

func (ck TypedKey[T]) Get(ctx context.Context) (T, bool) {
	return Get(ctx, ck)
}

func (ck TypedKey[T]) Set(ctx context.Context, newT T) context.Context {
	return Set(ctx, ck, newT)
}

func Get[T any](ctx context.Context, key TypedKey[T]) (T, bool) {
	var zT T
	vAny := ctx.Value(key)
	if vAny == nil {
		return zT, false
	}
	v, ok := vAny.(T)
	if !ok {
		return zT, false
	}
	return v, true
}

func Set[T any](ctx context.Context, key TypedKey[T], val T) context.Context {
	return context.WithValue(ctx, key, val)
}
