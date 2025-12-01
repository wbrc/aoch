package aoch

import (
	"iter"
	"slices"
)

// Values returns a new iterator that yields the values of the input iterator.
func Values[K, V any](it iter.Seq2[K, V]) iter.Seq[V] {
	return func(yield func(V) bool) {
		it(func(_ K, v V) bool {
			return yield(v)
		})
	}
}

// Filter returns a new iterator that yields only the elements for which the
// predicate function returns true.
func Filter[T any](it iter.Seq[T], f func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		it(func(x T) bool {
			if f(x) {
				return yield(x)
			}
			return true
		})
	}
}

// Filter2 returns a new iterator that yields only the elements for which the
// predicate function returns true.
func Filter2[K, V any](it iter.Seq2[K, V], f func(K, V) bool) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		it(func(k K, v V) bool {
			if f(k, v) {
				return yield(k, v)
			}
			return true
		})
	}
}

// Map returns a new iterator that yields the result of applying the function to
// each element.
func Map[T, U any](it iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		it(func(x T) bool {
			return yield(f(x))
		})
	}
}

// Map2 returns a new iterator that yields the result of applying the function
// to each element.
func Map2[K1, K2, V1, V2 any](it iter.Seq2[K1, V1], f func(K1, V1) (K2, V2)) iter.Seq2[K2, V2] {
	return func(yield func(K2, V2) bool) {
		it(func(k1 K1, v1 V1) bool {
			k2, v2 := f(k1, v1)
			return yield(k2, v2)
		})
	}
}

// Reduce applies the function to each element, accumulating the result.
func Reduce[T, U any](it iter.Seq[T], f func(U, T) U, init U) U {
	var acc = init
	it(func(x T) bool {
		acc = f(acc, x)
		return true
	})
	return acc
}

// Reduce2 applies the function to each element, accumulating the result.
func Reduce2[K, V, U any](it iter.Seq2[K, V], f func(U, K, V) U, init U) U {
	var acc = init
	it(func(k K, v V) bool {
		acc = f(acc, k, v)
		return true
	})
	return acc
}

// Count returns the number of elements in the iterator.
func Count[T any](it iter.Seq[T]) int {
	var n int
	for range it {
		n++
	}
	return n
}

// Group returns a new iterator where each element is an iterator of the
// elements seperated by the separator.
func Group[T comparable](it iter.Seq[T], sep T) iter.Seq[iter.Seq[T]] {
	return func(yield func(iter.Seq[T]) bool) {
		var group []T
		it(func(x T) bool {
			if x == sep {
				if len(group) > 0 {
					if !yield(slices.Values(group)) {
						return false
					}
					group = nil
				}
			} else {
				group = append(group, x)
			}
			return true
		})
		if len(group) > 0 {
			yield(slices.Values(group))
		}
	}
}
