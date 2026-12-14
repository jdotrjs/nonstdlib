package nsiter

import "iter"

// Convert a single-valued iterator to a two-valued iterator
// that yields the index and value.
func WithIndex[E any](seq iter.Seq[E]) iter.Seq2[int, E] {
	return func(yield func(int, E) bool) {
		i := 0
		for v := range seq {
			if !yield(i, v) {
				return
			}
			i++
		}
	}
}
