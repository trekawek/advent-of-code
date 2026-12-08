package part01

import (
	"slices"

	"github.com/trekawek/advent-of-code/aoc-2026/day07/common"
)

func Solve(lines []string, label string) string {
	locs := common.ParseLocations(lines)
	ls, ps := common.Solve(locs)
	p := ps[slices.Index(ls, label)]
	return p.String()
}
