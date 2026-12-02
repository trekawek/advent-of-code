package part01

func Solve(program string) int {
	var result int
	var pos int

	for _, i := range program {
		d, newPos := Dist(pos, i)

		result += d
		pos = newPos
	}

	return result
}
