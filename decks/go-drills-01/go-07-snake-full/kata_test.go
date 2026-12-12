package kata

import (
	"slices"
	"testing"
)

func first(int) int  { return 0 }
func last(n int) int { return n - 1 }

func TestNewGameSpawnsFoodOnFreeCell(t *testing.T) {
	g := NewGame(3, 3, first)
	if !slices.Equal(g.Body, []Point{{1, 1}}) || g.Dir != Right || g.Over || g.Food != (Point{0, 0}) {
		t.Fatalf("game: body %v food %v", g.Body, g.Food)
	}
	if got := NewGame(3, 3, last).Food; got != (Point{2, 2}) {
		t.Fatalf("food = %v, want the last free cell", got)
	}
}

func TestEatGrowAndRespawn(t *testing.T) {
	g := NewGame(5, 1, first)
	g.Food = Point{3, 0}
	if !g.Step() || !slices.Equal(g.Body, []Point{{3, 0}, {2, 0}}) || g.Food != (Point{0, 0}) {
		t.Fatalf("body %v food %v", g.Body, g.Food)
	}
	g.Turn(Left)
	if g.Dir != Right {
		t.Fatal("a two-segment snake cannot reverse")
	}
	if !g.Step() || g.Over || !slices.Equal(g.Body, []Point{{4, 0}, {3, 0}}) {
		t.Fatalf("body %v over %v", g.Body, g.Over)
	}
	if g.Step() || !g.Over {
		t.Fatal("want a wall collision")
	}
}

func TestOneSegmentMayReverse(t *testing.T) {
	g := NewGame(5, 5, first)
	g.Turn(Left)
	if !g.Step() || g.Body[0] != (Point{1, 2}) {
		t.Fatalf("body %v", g.Body)
	}
}

func TestFullBoard(t *testing.T) {
	g := NewGame(2, 1, first)
	g.Turn(Left)
	if !g.Step() || len(g.Body) != 2 || g.Food != (Point{-1, -1}) {
		t.Fatalf("body %v food %v", g.Body, g.Food)
	}
}
