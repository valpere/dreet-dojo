package kata

import "slices"

// Point is a board cell.
type Point struct{ X, Y int }

// Dir is the movement direction.
type Dir uint8

// Directions.
const (
	Up Dir = iota
	Down
	Left
	Right
)

var delta = map[Dir]Point{Up: {0, -1}, Down: {0, 1}, Left: {-1, 0}, Right: {1, 0}}

// Game is the state of one snake game.
type Game struct {
	Width, Height int
	Body          []Point // Body[0] is the head
	Food          Point
	Dir           Dir
	Over          bool
	rnd           func(n int) int
}

// NewGame places a one-segment snake in the centre and spawns food.
func NewGame(width, height int, rnd func(n int) int) *Game {
	g := &Game{Width: width, Height: height, Dir: Right, Body: []Point{{width / 2, height / 2}}, rnd: rnd}
	g.spawn()
	return g
}

// Turn changes the direction; a longer snake cannot reverse.
func (g *Game) Turn(d Dir) {
	a, b := delta[g.Dir], delta[d]
	if len(g.Body) > 1 && a.X == -b.X && a.Y == -b.Y {
		return
	}
	g.Dir = d
}

// Step advances one tick and reports whether the game goes on.
func (g *Game) Step() bool {
	if g.Over {
		return false
	}
	d := delta[g.Dir]
	next := Point{g.Body[0].X + d.X, g.Body[0].Y + d.Y}
	eating := next == g.Food
	body := g.Body
	if !eating {
		body = body[:len(body)-1]
	}
	if next.X < 0 || next.Y < 0 || next.X >= g.Width || next.Y >= g.Height || slices.Contains(body, next) {
		g.Over = true
		return false
	}
	g.Body = append([]Point{next}, body...)
	if eating {
		g.spawn()
	}
	return true
}

func (g *Game) spawn() {
	var free []Point
	for y := range g.Height {
		for x := range g.Width {
			if p := (Point{x, y}); !slices.Contains(g.Body, p) {
				free = append(free, p)
			}
		}
	}
	if len(free) == 0 {
		g.Food = Point{-1, -1}
		return
	}
	g.Food = free[g.rnd(len(free))]
}
