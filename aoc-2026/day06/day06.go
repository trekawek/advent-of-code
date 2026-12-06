package main

import (
	"fmt"

	"github.com/trekawek/advent-of-code/aoc-2026/day06/part01"
	"github.com/trekawek/advent-of-code/aoc-2026/day06/part02"
	"github.com/trekawek/advent-of-code/aoc-2026/utils"
)

func main() {
	lines := utils.ReadAllLines("input.txt")

	var result int
	switch utils.GetPartNumber() {
	case 1:
		fmt.Println(part01.Solve(lines))
	case 2:
		fmt.Println(part02.Solve(lines, 2026, []part02.Coords{
			part02.NewCords(1, 47, 30),
			part02.NewCords(2, 29, 59),
			part02.NewCords(3, 56, 35),
		}))
	default:
		panic(fmt.Errorf("invalid part number: %d", result))
	}
}
