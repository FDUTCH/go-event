package event

import (
	"slices"
)

// removeFn copies slice removing one element from copy.
func removeFn[T any](s []T, del func(T) bool) []T {
	i := slices.IndexFunc(s, del)
	if i == -1 {
		return s
	}
	s2 := make([]T, len(s)-1)
	copy(s2, s[:i])
	copy(s2[i:], s[i+1:])
	return s2
}

// insertFn copies slice inserting element into a copy.
func insertFn[T any](s []T, idx int, element T) []T {
	newArr := make([]T, 0, len(s)+1)
	copy(newArr, s)
	newArr = append(newArr, s[:idx]...)
	newArr = append(newArr, element)
	return append(newArr, s[idx:]...)
}
