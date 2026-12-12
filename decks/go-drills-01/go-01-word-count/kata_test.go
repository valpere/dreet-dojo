package kata

import (
	"maps"
	"testing"
)

func TestWordCount(t *testing.T) {
	tests := []struct {
		name, in string
		want     map[string]int
	}{
		{"empty", "", map[string]int{}},
		{"blank", " \t\n", map[string]int{}},
		{"case", "Go go GO", map[string]int{"go": 3}},
		{"separators", "a\tb\n a", map[string]int{"a": 2, "b": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WordCount(tt.in)
			if got == nil || !maps.Equal(got, tt.want) {
				t.Fatalf("WordCount(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
