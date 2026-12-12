package kata

import (
	"slices"
	"testing"
)

func TestSplitAndAppend(t *testing.T) {
	for _, cut := range []int{0, 2, 5} {
		base := []int{1, 2, 3, 4, 5}
		orig := slices.Clone(base)

		left, right := SplitAndAppend(base, cut, 99)

		if want := append(slices.Clone(orig[:cut]), 99); !slices.Equal(left, want) {
			t.Fatalf("cut %d: left = %v, want %v", cut, left, want)
		}
		if !slices.Equal(right, orig[cut:]) {
			t.Fatalf("cut %d: right = %v, want %v", cut, right, orig[cut:])
		}
		if !slices.Equal(base, orig) {
			t.Fatalf("cut %d: base changed to %v", cut, base)
		}
	}
}
