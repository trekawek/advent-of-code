package part02

func Solve(field []string) int {
	height := len(field)
	width := len(field[0])
	squares := 0
	for x := range width {
		for y := range height {
			if field[y][x] != '#' {
				continue
			}

			m := width - x
			n := height - y
			for a := 1; a < m; a++ {
				for b := 0; b < n; b++ {
					if a == 0 && b == 0 {
						continue
					}
					if isSquare(field, x, y, a, b) {
						squares++
					}
				}
			}
		}
	}
	return squares
}

func isSquare(field []string, x, y, a, b int) bool {
	i := x
	j := y
	if !isTree(field, i, j) {
		return false
	}
	i += a
	j += b
	if !isTree(field, i, j) {
		return false
	}
	i -= b
	j += a
	if !isTree(field, i, j) {
		return false
	}
	i -= a
	j -= b
	if !isTree(field, i, j) {
		return false
	}
	return true
}

func isTree(field []string, x, y int) bool {
	if x < 0 || y < 0 {
		return false
	}
	if y >= len(field) {
		return false
	}
	if x >= len(field[y]) {
		return false
	}
	return field[y][x] == '#'
}
