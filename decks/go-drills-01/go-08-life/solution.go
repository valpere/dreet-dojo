package kata

// Next returns the next generation of grid.
func Next(grid [][]bool) [][]bool {
	out := make([][]bool, len(grid))
	for y, row := range grid {
		out[y] = make([]bool, len(row))
		for x, alive := range row {
			n := 0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					ny, nx := y+dy, x+dx
					if (dy != 0 || dx != 0) && ny >= 0 && ny < len(grid) && nx >= 0 && nx < len(grid[ny]) && grid[ny][nx] {
						n++
					}
				}
			}
			out[y][x] = n == 3 || (alive && n == 2)
		}
	}
	return out
}
