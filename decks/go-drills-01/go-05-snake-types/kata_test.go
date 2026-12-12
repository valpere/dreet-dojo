package kata

import "testing"

func TestNewGame(t *testing.T) {
	g := NewGame(10, 6)
	want := Point{X: 5, Y: 3}
	if g.Width != 10 || g.Height != 6 || g.Dir != Right || g.Over {
		t.Fatalf("game = %+v", g)
	}
	if g.Len() != 1 || g.Head() != want || g.Body[0] != want {
		t.Fatalf("body = %v, want [%v]", g.Body, want)
	}
	if _, ok := g.Occupied[want]; !ok || len(g.Occupied) != 1 {
		t.Fatalf("occupied = %v", g.Occupied)
	}
}

func TestContracts(t *testing.T) {
	g := NewGame(3, 3)
	var _ func() bool = g.Step
	var _ Point = g.Food
	if Up == Down || Left == Right {
		t.Fatal("directions must differ")
	}
}
