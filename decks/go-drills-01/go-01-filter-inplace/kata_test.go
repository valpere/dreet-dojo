package kata

import (
	"slices"
	"testing"
)

func TestFilterInPlace(t *testing.T) {
	s := []int{1, 2, 3, 4, 5, 6}
	got := Filter(s, func(v int) bool { return v%2 == 0 })
	if !slices.Equal(got, []int{2, 4, 6}) {
		t.Fatalf("got %v, want [2 4 6]", got)
	}
	if &got[0] != &s[0] {
		t.Fatal("result must reuse the array of s")
	}
	if !slices.Equal(s[3:], []int{0, 0, 0}) {
		t.Fatalf("tail = %v, want zeros", s[3:])
	}
}

func TestFilterReleasesPointers(t *testing.T) {
	a, b := 1, 2
	s := []*int{&a, &b}
	got := Filter(s, func(p *int) bool { return *p == 2 })
	if len(got) != 1 || got[0] != &b || s[1] != nil {
		t.Fatalf("got %v, s = %v", got, s)
	}
}

func TestFilterEmpty(t *testing.T) {
	if got := Filter([]int(nil), func(int) bool { return true }); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}
