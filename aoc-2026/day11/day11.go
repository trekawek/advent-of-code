package main

import (
	"fmt"

	"github.com/trekawek/advent-of-code/aoc-2026/day11/part01"
	"github.com/trekawek/advent-of-code/aoc-2026/day11/part02"
	"github.com/trekawek/advent-of-code/aoc-2026/utils"
)

func main() {
	lines := utils.ReadAllLines("input.txt")

	var result string
	switch utils.GetPartNumber() {
	case 1:
		fmt.Println(part01.Solve(lines))
	case 2:
		fmt.Println(len(part02.Solve(lines, 2026)))
	default:
		panic(fmt.Errorf("invalid part number: %s", result))
	}
}
