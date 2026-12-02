package main

import (
	"fmt"

	"github.com/trekawek/advent-of-code/aoc-2026/day02/part01"
	"github.com/trekawek/advent-of-code/aoc-2026/day02/part02"
	"github.com/trekawek/advent-of-code/aoc-2026/utils"
)

func main() {
	lines := utils.ReadAllLines("input.txt")

	var result int
	switch utils.GetPartNumber() {
	case 1:
		result = part01.Solve(lines[0])
	case 2:
		result = part02.Solve([]rune(lines[0]))
	default:
		panic(fmt.Errorf("invalid part number: %d", result))
	}

	fmt.Println(result)
}
