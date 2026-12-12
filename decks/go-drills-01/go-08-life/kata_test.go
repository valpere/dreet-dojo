package kata

import (
	"slices"
	"strings"
	"testing"
)

func parse(rows ...string) [][]bool {
	g := make([][]bool, len(rows))
	for y, row := range rows {
		for _, c := range row {
			g[y] = append(g[y], c == '#')
		}
	}
	return g
}

func render(g [][]bool) string {
	var b strings.Builder
	for _, row := range g {
		for _, alive := range row {
			if alive {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('/')
	}
	return b.String()
}

func TestNext(t *testing.T) {
	tests := []struct{ in, want []string }{
		{[]string{"...", "###", "..."}, []string{".#.", ".#.", ".#."}},
		{[]string{"##..", "##..", "...."}, []string{"##..", "##..", "...."}},
		{[]string{"#.#", "...", "#.#"}, []string{"...", "...", "..."}},
		{[]string{"##", "#."}, []string{"##", "##"}},
		{[]string{"###"}, []string{".#."}},
	}
	for _, tt := range tests {
		in := parse(tt.in...)
		orig := render(in)
		got := Next(in)
		if want := render(parse(tt.want...)); render(got) != want {
			t.Fatalf("Next(%s) = %s, want %s", orig, render(got), want)
		}
		if render(in) != orig {
			t.Fatalf("input changed: %s", render(in))
		}
	}
}

func TestNextEmpty(t *testing.T) {
	if got := Next(nil); len(got) != 0 || !slices.Equal(Next([][]bool{{}})[0], []bool{}) {
		t.Fatalf("got %v", got)
	}
}
