package part02

import (
	"strings"

	"github.com/trekawek/advent-of-code/aoc-2026/day04/part01"
)

func Solve(barcodes []string) int {
	barcode := strings.Join(barcodes, "")
	return part01.Solve([]string{barcode})
}
