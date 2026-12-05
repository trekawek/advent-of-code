package part01

import (
	"strings"

	"github.com/trekawek/advent-of-code/aoc-2026/day05/cmd"
)

func Solve(s string) int {
	var cmds []cmd.Cmd
	for _, b := range strings.Split(s, " ") {
		cmds = append(cmds, cmd.ParseCmd(b))
	}

	res := allResults(cmds, 3, 0, map[int]bool{}, 0)

	total := 0
	for r := range res {
		total += r
	}

	return total
}

func allResults(cmds []cmd.Cmd, maxLength int, acc int, allRes map[int]bool, length int) map[int]bool {
	if !allRes[acc] {
		allRes[acc] = true
	}
	if length == maxLength {
		return allRes
	}

	for _, c := range cmds {
		allResults(cmds, maxLength, c.Apply(acc), allRes, length+1)
	}

	return allRes
}
