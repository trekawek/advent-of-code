package part01

import (
	"github.com/trekawek/advent-of-code/aoc-2026/day07/common"
)

func Solve(lines []string, label string) string {
	_, m := common.ParseLocations(lines)
	p := m[label]
	return p.String()
}
