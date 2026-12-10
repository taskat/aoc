package set

import "github.com/taskat/aoc/pkg/utils/maps"

// Set is a set. It is implemented as a map with empty structs.
type Set[T comparable] map[T]struct{}

// FromSlice creates a new set from a slice.
func FromSlice[T comparable](s []T) Set[T] {
	result := make(Set[T])
	for _, e := range s {
		result[e] = struct{}{}
	}
	return result
}

// New creates a new set.
func New[T comparable]() Set[T] {
	return make(Set[T])
}

// Add adds an element to the set.
func (s Set[T]) Add(e T) {
	s[e] = struct{}{}
}

// Contains checks if the set contains an element.
func (s Set[T]) Contains(e T) bool {
	_, ok := s[e]
	return ok
}

// Delete deletes an element from the set.
func (s Set[T]) Delete(e T) {
	delete(s, e)
}

// DeleteIf deletes an element from the set if the predicate function returns true.
// It returns the number of deleted elements.
func (s Set[T]) DeleteIf(f func(T) bool) int {
	count := 0
	for k := range s {
		if f(k) {
			delete(s, k)
			count++
		}
	}
	return count
}

// Filter filters the set based on a predicate function.
func Filter[T comparable](s Set[T], f func(T) bool) Set[T] {
	filteredSet := New[T]()
	for k := range s {
		if f(k) {
			filteredSet.Add(k)
		}
	}
	return filteredSet
}

// Intersect returns the two sets intersection
func (s Set[T]) Intersect(other Set[T]) Set[T] {
	intersection := Set[T]{}
	for v1 := range s {
		for v2 := range other {
			if v1 == v2 {
				intersection[v1] = struct{}{}
			}
		}
	}
	return intersection
}

// Length returns the number of elements in the set.
func (s Set[T]) Length() int {
	return len(s)
}

// Map applies a function to all elements of the set.
func Map[T, U comparable](s Set[T], f func(T) U) Set[U] {
	fWrapper := func(e T, _ struct{}) (U, struct{}) {
		return f(e), struct{}{}
	}
	return maps.Map(s, fWrapper)
}

// Merge merges two sets into a new set.
func (s Set[T]) Merge(other Set[T]) Set[T] {
	result := make(Set[T])
	for k := range s {
		result.Add(k)
	}
	for k := range other {
		result.Add(k)
	}
	return result
}

// Reduce reduces the set to a single value.
func Reduce[T comparable, U any](s Set[T], f func(U, T) U, initialValue U) U {
	result := initialValue
	for value := range s {
		result = f(result, value)
	}
	return result
}

// Subtract returns a new set, that is the original set minus the elements in the
// other set
func (s Set[T]) Subtract(other Set[T]) Set[T] {
	result := New[T]()
	for v := range s {
		if !other.Contains(v) {
			result.Add(v)
		}
	}
	return result
}

// ToSlice converts the set to a slice.
func (s Set[T]) ToSlice() []T {
	result := make([]T, 0, len(s))
	for k := range s {
		result = append(result, k)
	}
	return result
}
