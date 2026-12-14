package nsslices

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jdotrjs/nonstdlib/set"
)

func GroupBy[T any, K comparable](slc []T, getKey func(T) K) map[K][]T {
	groups := map[K][]T{}

	for _, e := range slc {
		key := getKey(e)
		_, hasKey := groups[key]
		if !hasKey {
			groups[key] = []T{}
		}
		groups[key] = append(groups[key], e)
	}

	return groups
}

func GroupBySingle[T any, K comparable](slc []T, getKey func(T) K) map[K]T {
	grp, _ := GroupBySingleErr(slc, getKey)
	return grp
}

func GroupBySingleErr[T any, K comparable](slc []T, getKey func(T) K) (map[K]T, error) {
	groups := map[K]T{}

	dupes := set.New[K]()

	for _, e := range slc {
		key := getKey(e)
		if _, ok := groups[key]; ok {
			dupes.Add(key)
		}
		groups[key] = e
	}

	var err error
	if dupes.Size() > 0 {
		dupeKeys := strings.Join(
			Map(
				slices.Collect(dupes.All()),
				func(key K) string { return fmt.Sprintf("%v", key) }),
			", ")
		err = fmt.Errorf("unexpected duplicates: %s", dupeKeys)
	}
	return groups, err
}

func NotNil[T any](slice []*T) []*T {
	result := []*T{}
	for _, v := range slice {
		if v != nil {
			result = append(result, v)
		}
	}
	return result
}

// Filter returns a new slice containing elements that satisfy the predicate function.
func Filter[T any](slice []T, predicate func(T) bool) []T {
	result := []T{}
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

func FilterIndex[T any](slice []T, predicate func(int, T) bool) []T {
	results := []T{}
	for idx, v := range slice {
		if predicate(idx, v) {
			results = append(results, v)
		}
	}
	return results
}

func ForEach[T any](slice []T, fn func(T)) {
	for _, e := range slice {
		fn(e)
	}
}

// Map returns a new slice containing elements with a transformation applied.
func Map[T any, T2 any](slice []T, f func(T) T2) []T2 {
	newSlc, _ := MapErr(slice, func(t T) (T2, error) { return f(t), nil })
	return newSlc
}

// returns a new slice containing elements with a transform applied or error if the transformation failed
func MapErr[T any, T2 any](slice []T, f func(T) (T2, error)) ([]T2, error) {
	result := make([]T2, 0, len(slice))
	for _, v := range slice {
		newT, err := f(v)
		if err != nil {
			return nil, err
		}
		result = append(result, newT)
	}
	return result, nil

}

func Flatten[T any](lists [][]T) []T {
	res := []T{}
	for _, list := range lists {
		res = append(res, list...)
	}
	return res
}

func StrToBytes(s ...string) [][]byte {
	return Map(s, func(s string) []byte { return []byte(s) })
}

// Visit each of the elements in order stopping the walk if the function
// returns true.
func Visit[T any](slc []T, fn func(T) bool) {
	if slices.ContainsFunc(slc, fn) {
		return
	}
}

func VisitR[T any](slc []T, fn func(T) bool) {
	for idx := len(slc) - 1; idx >= 0; idx-- {
		if fn(slc[idx]) {
			return
		}
	}
}

// Returns true if any of the elements return true for the predicate
func Any[T any](slc []T, predicate func(T) bool) bool {
	return slices.ContainsFunc(slc, predicate)
}

// Returns true if the predicate returns true for all elements, otherwise false
func Every[T any](slc []T, predicate func(T) bool) bool {
	for _, e := range slc {
		if !predicate(e) {
			return false
		}
	}
	return true
}

func FirstFuncE[T any](slc []T, predicate func(T) (bool, error)) (int, error) {
	for i := range slc {
		if match, err := predicate(slc[i]); err != nil {
			return -1, err
		} else if match {
			return i, nil
		}
	}
	return -1, nil
}

func LastFuncE[T any](slc []T, predicate func(T) (bool, error)) (int, error) {
	for i := len(slc) - 1; i >= 0; i-- {
		if match, err := predicate(slc[i]); err != nil {
			return -1, err
		} else if match {
			return i, nil
		}
	}
	return -1, nil
}

func IsValidIndex[T any](slc []T, idx int) bool {
	return len(slc) > idx && idx >= 0
}
