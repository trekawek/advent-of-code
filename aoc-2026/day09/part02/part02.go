package part02

import "github.com/trekawek/advent-of-code/aoc-2026/day09/part01"

func repair(field part01.Field) part01.Field {
	return field
}

func Solve(lines []string) int {
	return repair(part01.ToField(lines).Deduce()).Cost()
}
