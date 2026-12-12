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

// NewGame places a one-segment snake in the centre, heading right.
func NewGame(width, height int) *Game {
	start := Point{X: width / 2, Y: height / 2}
	return &Game{
		Width: width, Height: height, Dir: Right,
		Body: []Point{start}, Occupied: map[Point]struct{}{start: {}},
	}
}

// Head is the first segment.
func (g *Game) Head() Point { return g.Body[0] }

// Len is the number of segments.
func (g *Game) Len() int { return len(g.Body) }

// Step is written in the next card.
func (g *Game) Step() bool { return false }
