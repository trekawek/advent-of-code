package part02

import (
	"fmt"

	"github.com/trekawek/advent-of-code/aoc-2026/day06/part01"
)

func findV(grid [][]int, id int) (int, int) {
	for y, line := range grid {
		for x, v := range line {
			if v == id {
				return x, y
			}
		}
	}
	return 0, 0
}

func Solve(lines []string) string {
	grid := part01.GetGrid(lines)
	x, y := findV(grid, 1)
	res := fmt.Sprintf("%d,%d", x, y)
	return res
}
