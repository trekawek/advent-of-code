package part01

func Solve(field []string) int {
	height := len(field)
	width := len(field[0])
	squares := 0
	for x := range width {
		for y := range height {
			if field[y][x] != '#' {
				continue
			}

			m := min(width-x, height-y)
			for z := 1; z < m; z++ {
				if isSquare(field, x, y, z) {
					squares++
				}
			}
		}
	}
	return squares
}

func isSquare(field []string, x, y, a int) bool {
	if field[y][x] != '#' {
		return false
	}
	if field[y][x+a] != '#' {
		return false
	}
	if field[y+a][x] != '#' {
		return false
	}
	if field[y+a][x+a] != '#' {
		return false
	}
	return true
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
