package part02

import (
	"strings"

	"github.com/trekawek/advent-of-code/aoc-2026/day05/cmd"
)

func Solve(s string) int {
	var cmds []cmd.Cmd
	for _, b := range strings.Split(s, " ") {
		cmds = append(cmds, cmd.ParseCmd(b))
	}

	res := allResults(cmds, 0, map[int]bool{})

	total := 0
	for r := range res {
		total += r
	}

	return total
}

func allResults(cmds []cmd.Cmd, acc int, allRes map[int]bool) map[int]bool {
	if acc > 9999 {
		return allRes
	}
	if allRes[acc] {
		return allRes
	}
	allRes[acc] = true

	for _, c := range cmds {
		allResults(cmds, c.Apply(acc), allRes)
	}

	return allRes
}
