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
	// TODO
	return true
}
