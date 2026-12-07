package part01

import (
	"fmt"

	"github.com/trekawek/advent-of-code/aoc-2026/day07/common"
)

func Solve(lines []string, label string) string {
	m := common.ParseLocations(lines)
	x, y := m[label].GetLocation(m)
	return fmt.Sprintf("%d,%d", x, y)
}
