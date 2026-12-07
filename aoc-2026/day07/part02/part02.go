package part02

import (
	"fmt"
	"slices"

	"github.com/trekawek/advent-of-code/aoc-2026/day07/common"
)

func Solve(lines []string) string {
	_, ps := common.ParseLocations(lines)

	grid := map[int]map[int]bool{}
	var xs, ys []int
	for _, p := range ps {
		col, ok := grid[p.X]
		if !ok {
			col = map[int]bool{}
			grid[p.X] = col
		}
		col[p.Y] = true

		xs = append(xs, p.X)
		ys = append(ys, p.Y)
	}

	slices.Sort(xs)
	slices.Sort(ys)
	xs = slices.Compact(xs)
	ys = slices.Compact(ys)

	for _, y := range ys {
		for _, x := range xs {
			if grid[x][y] {
				fmt.Printf("#")
			} else {
				fmt.Printf(" ")
			}
		}
		fmt.Println()
	}

	return ""
}
