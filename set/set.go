package set

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"strings"
)

// Traditional HashSet, but go.
type Set[T comparable] interface {
	Add(v T)
	Remove(v T) bool
	Has(v T) bool
	Size() int

	Merge(o Set[T])

	Values() []T
	All() iter.Seq[T]
	Equals(o Set[T]) bool
}

// Creates a new empty set for T.
func New[T comparable]() Set[T] {
	return set[T]{}
}

func Of[T comparable](e T) Set[T] {
	s := New[T]()
	s.Add(e)
	return s
}

func FromMapKeys[T comparable, V any](input map[T]V) Set[T] {
	set := New[T]()
	for k := range input {
		set.Add(k)
	}
	return set
}

func FromMap[T comparable, K comparable, V any](input map[K]V, getV func(K, V) T) Set[T] {
	set := New[T]()
	for k, v := range input {
		set.Add(getV(k, v))
	}
	return set
}

// Creates a new set populated by the contents of the provided slice.
func FromSlice[T comparable](slc []T) Set[T] {
	s := set[T]{}
	for _, t := range slc {
		s.Add(t)
	}
	return s
}

func FromSliceFunc[T any, K comparable](slc []T, fn func(T) K) Set[K] {
	s := set[K]{}
	for _, e := range slc {
		s.Add(fn(e))
	}
	return s
}

func With[T comparable](ele ...T) Set[T] {
	return FromSlice(ele)
}

type set[T comparable] map[T]struct{}

func (s set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s set[T]) Remove(v T) bool {
	_, hasV := s[v]
	delete(s, v)
	return hasV
}

func (s set[T]) Has(v T) bool {
	_, hasV := s[v]
	return hasV
}

func (s set[T]) Size() int {
	return len(s)
}

func (s set[T]) Merge(o Set[T]) {
	if o == nil {
		return
	}

	for k := range o.All() {
		s.Add(k)
	}
}

func (s set[T]) Values() []T {
	slc := []T{}
	for e := range s.All() {
		slc = append(slc, e)
	}
	return slc
}

func (s set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for k := range s {
			if !yield(k) {
				return
			}
		}
	}
}

func (s set[T]) Equals(o Set[T]) bool {
	if o == nil {
		return false
	}
	if s.Size() != o.Size() {
		return false
	}
	for k := range s {
		if !o.Has(k) {
			return false
		}
	}
	return true
}

func (s set[T]) String() string {
	keys := []string{}
	for k := range s {
		keys = append(keys, fmt.Sprintf("%v", k))
	}
	return "{" + strings.Join(keys, ", ") + "}"
}

func Equals[T comparable](s1 Set[T], s2 Set[T]) bool {
	if s1 == nil && s2 == nil {
		return true
	}
	if s1 != nil && s2 == nil {
		return false
	}

	if s1.Size() != s2.Size() {
		return false
	}

	for k := range s1.All() {
		if !s2.Has(k) {
			return false
		}
	}
	return true
}

// Removes all keys in s2 from s1
func Subtract[T comparable](s1 Set[T], s2 Set[T]) Set[T] {
	if s1 == nil { // nil - s2 => nil
		return nil
	}
	if s2 == nil { // s1 - nil => s1
		return s1
	}

	result := New[T]()
	for v := range s1.All() {
		if !s2.Has(v) {
			result.Add(v)
		}
	}
	return result
}

func AddAll[T comparable](s Set[T], all []T) {
	for _, e := range all {
		s.Add(e)
	}
}

func AddIter[T comparable](s1 Set[T], items iter.Seq[T]) {
	for item := range items {
		s1.Add(item)
	}
}

func Sorted[T cmp.Ordered](s Set[T]) []T {
	keys := slices.Collect(s.All())
	slices.Sort(keys)
	return keys
}

func Clone[T comparable](s Set[T]) Set[T] {
	newSet := New[T]()
	AddIter(newSet, s.All())
	return newSet
}
