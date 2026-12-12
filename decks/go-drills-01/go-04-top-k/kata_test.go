package kata

import (
	"slices"
	"testing"
)

func TestTopK(t *testing.T) {
	const text = "b a c B\tc c\nd a"
	tests := []struct {
		text string
		k    int
		want []string
	}{
		{text, 1, []string{"c"}},
		{text, 3, []string{"c", "a", "b"}},
		{text, 99, []string{"c", "a", "b", "d"}},
		{text, 0, nil},
		{text, -1, nil},
		{"", 3, nil},
	}
	for _, tt := range tests {
		// Repeated runs catch an order that depends on map iteration.
		for range 20 {
			if got := TopK(tt.text, tt.k); !slices.Equal(got, tt.want) {
				t.Fatalf("TopK(%q, %d) = %v, want %v", tt.text, tt.k, got, tt.want)
			}
		}
	}
}
