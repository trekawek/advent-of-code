package part02

import "github.com/trekawek/advent-of-code/aoc-2026/day02/part01"

func Solve(program []rune) int {
	var result int
	var pos int

	for i := range program {
		j := findIns(pos, program[i:]) + i
		swap(program, i, j)
		d, newPos := part01.Dist(pos, program[i])
		result += d
		pos = newPos
	}

	return result
}

func findIns(pos int, program []rune) int {
	max := 0
	k := 0
	for i, j := range program {
		d, _ := part01.Dist(pos, j)

		if d > max {
			max = d
			k = i
		}
	}
	return k
}

func swap[S ~[]E, E any](s S, i int, j int) {
	tmp := s[j]
	s[j] = s[i]
	s[i] = tmp
}
