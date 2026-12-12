Лише каркас змійки, щоб тести компілювалися:

- `Point{X, Y int}`; `Dir` з константами `Up, Down, Left, Right`.
- `Game`: `Width, Height int`, `Body []Point` (голова — `Body[0]`), `Occupied map[Point]struct{}`, `Food Point`, `Dir Dir`, `Over bool`.
- `NewGame(width, height int) *Game`: один сегмент у центрі (`width/2, height/2`), напрямок `Right`.
- Методи `Head() Point`, `Len() int`, `Step() bool` (`Step` поки повертає `false`).
