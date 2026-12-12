package kata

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

// Game is the state of one snake game.
type Game struct {
	Width, Height int
	Body          []Point // Body[0] is the head
	Occupied      map[Point]struct{}
	Food          Point
	Dir           Dir
	Over          bool
}

// Step advances one tick and reports whether the game goes on.
func (g *Game) Step() bool {
	if g.Over {
		return false
	}
	next := g.Body[0]
	switch g.Dir {
	case Up:
		next.Y--
	case Down:
		next.Y++
	case Left:
		next.X--
	case Right:
		next.X++
	}
	eating := next == g.Food
	tail := g.Body[len(g.Body)-1]
	_, hit := g.Occupied[next]
	if !eating && next == tail {
		hit = false
	}
	if next.X < 0 || next.Y < 0 || next.X >= g.Width || next.Y >= g.Height || hit {
		g.Over = true
		return false
	}
	if !eating {
		delete(g.Occupied, tail)
		g.Body = g.Body[:len(g.Body)-1]
	}
	g.Body = append([]Point{next}, g.Body...)
	g.Occupied[next] = struct{}{}
	return true
}
