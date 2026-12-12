package kata

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// TopK returns the k most frequent words of text.
func TopK(text string, k int) []string {
	counts := map[string]int{}
	for w := range strings.FieldsSeq(strings.ToLower(text)) {
		counts[w]++
	}
	words := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), strings.Compare(a, b))
	})
	return words[:max(0, min(k, len(words)))]
}
