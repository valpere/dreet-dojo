package kata

// SplitAndAppend splits base at cut and appends extra to the left part.
func SplitAndAppend(base []int, cut, extra int) (left, right []int) {
	left = base[:cut:cut]
	right = base[cut:]
	left = append(left, extra)
	return left, right
}
