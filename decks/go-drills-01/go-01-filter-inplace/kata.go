package kata

// Filter keeps the elements accepted by keep, reusing the array of s.
func Filter[T any](s []T, keep func(T) bool) []T {
	// TODO: collect in place, zero the tail, return the shorter slice.
	return s
}
