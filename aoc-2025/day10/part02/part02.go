package part02

import (
	"slices"

	"github.com/trekawek/advent-of-code/aoc-2025/day10/part01"
)

func getJoltageState(m part01.Machine, presses []int) []int {
	var state []int
	for range len(m.Joltage) {
		state = append(state, 0)
	}
	for _, p := range presses {
		for _, b := range m.Buttons[p] {
			state[b]++
		}
	}
	return state
}

func solveMachine(m part01.Machine) int {
	l := 1
	for {
		for presses := range part01.GenerateSequences(l, len(m.Buttons)) {
			if slices.Equal(getJoltageState(m, presses), m.Joltage) {
				return l
			}
		}
		l++
	}
}

func Solve(lines []string) int {
	var s int
	for _, l := range lines {
		m := part01.Parse(l)
		s += solveMachine(m)
	}
	return s
}
