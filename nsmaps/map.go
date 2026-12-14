package nsmaps

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := []K{}
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func SortedKeysFunc[K comparable, V any](m map[K]V, cmp func(k1, k2 K) int) []K {
	keys := []K{}
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, cmp)
	return keys
}

func Keys[K comparable, V any](m map[K]V) []K {
	return slices.Collect(maps.Keys(m))
}

func Values[K comparable, V any](m map[K]V) []V {
	return slices.Collect(maps.Values(m))
}

func FromKV[K comparable, V any](k []K, v []V) (map[K]V, error) {
	res := map[K]V{}
	if len(k) != len(v) {
		return res, fmt.Errorf("key & value sets must match lenths: %d keys, %d values", len(k), len(v))
	}
	for i, key := range k {
		res[key] = v[i]
	}
	return res, nil
}

// returns values of m in the order specified by keyOrder. If a value
// is not present in m that is represented in keyOrder a placeholder
// is not included in the result.
func OrderedValues[K comparable, V any](m map[K]V, keyOrder []K) []V {
	values := []V{}
	for _, k := range keyOrder {
		if v, ok := m[k]; ok {
			values = append(values, v)
		}
	}
	return values
}

func MapValues[K comparable, V any, V2 any](m map[K]V, fn func(V) V2) map[K]V2 {
	newMap := map[K]V2{}
	for k, v := range m {
		newMap[k] = fn(v)
	}
	return newMap
}

func String[K comparable, V any](m map[K]V) string {
	parts := []string{}
	for k, v := range m {
		parts = append(parts, fmt.Sprintf("'%v' => '%v'", k, v))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func ContainsCheck[K comparable, V any](m map[K]V) func(K) bool {
	return func(tgt K) bool {
		_, ok := m[tgt]
		return ok
	}
}

func MissingCheck[K comparable, V any](m map[K]V) func(K) bool {
	return func(tgt K) bool {
		_, ok := m[tgt]
		return !ok
	}
}

func Contains[K comparable, V any](m map[K]V, key K) bool {
	_, ok := m[key]
	return ok
}
