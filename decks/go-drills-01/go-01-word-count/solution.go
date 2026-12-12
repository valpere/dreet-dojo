package kata

import "strings"

// WordCount counts case-insensitive words in s.
func WordCount(s string) map[string]int {
	counts := map[string]int{}
	for w := range strings.FieldsSeq(strings.ToLower(s)) {
		counts[w]++
	}
	return counts
}
