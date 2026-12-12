package kata

import (
	"slices"
	"testing"
)

func game(dir Dir, body ...Point) *Game {
	g := &Game{Width: 5, Height: 5, Dir: dir, Food: Point{4, 4}, Body: body, Occupied: map[Point]struct{}{}}
	for _, p := range body {
		g.Occupied[p] = struct{}{}
	}
	return g
}

func check(t *testing.T, g *Game, body ...Point) {
	t.Helper()
	if !slices.Equal(g.Body, body) {
		t.Fatalf("body = %v, want %v", g.Body, body)
	}
	if len(g.Occupied) != len(body) {
		t.Fatalf("occupied = %v, want the cells of %v", g.Occupied, body)
	}
	for _, p := range body {
		if _, ok := g.Occupied[p]; !ok {
			t.Fatalf("occupied lacks %v", p)
		}
	}
}

func TestStepMoves(t *testing.T) {
	for dir, want := range map[Dir]Point{Up: {2, 1}, Down: {2, 3}, Left: {1, 2}, Right: {3, 2}} {
		g := game(dir, Point{2, 2})
		if !g.Step() {
			t.Fatal("Step = false")
		}
		check(t, g, want)
	}
}

func TestStepGrowsOnFood(t *testing.T) {
	g := game(Right, Point{1, 0}, Point{0, 0})
	g.Food = Point{2, 0}
	if !g.Step() {
		t.Fatal("Step = false")
	}
	check(t, g, Point{2, 0}, Point{1, 0}, Point{0, 0})
}

func TestStepMayEnterFreedTail(t *testing.T) {
	g := game(Down, Point{0, 0}, Point{1, 0}, Point{1, 1}, Point{0, 1})
	if !g.Step() {
		t.Fatal("moving into the freed tail cell is legal")
	}
	check(t, g, Point{0, 1}, Point{0, 0}, Point{1, 0}, Point{1, 1})
}

func TestStepCollisions(t *testing.T) {
	wall := game(Left, Point{0, 0})
	self := game(Down, Point{1, 0}, Point{2, 0}, Point{2, 1}, Point{1, 1}, Point{0, 1})
	for _, g := range []*Game{wall, self} {
		before := slices.Clone(g.Body)
		if g.Step() || !g.Over {
			t.Fatalf("want a collision for %v", before)
		}
		check(t, g, before...)
		g.Dir = Right
		if g.Step() {
			t.Fatal("a finished game must not move")
		}
		check(t, g, before...)
	}
}
