package part01

import (
	"slices"
	"strconv"
	"strings"
)

type Machine struct {
	lights  []bool
	buttons [][]int
	joltage []int
}

func Parse(str string) Machine {
	var m Machine = Machine{}
	for _, e := range strings.Split(str, " ") {
		switch e[0] {
		case '[':
			for _, l := range e[1 : len(e)-1] {
				m.lights = append(m.lights, l == '#')
			}
		case '(':
			var indexes []int
			for _, i := range strings.Split(e[1:len(e)-1], ",") {
				j, err := strconv.Atoi(i)
				if err != nil {
					panic(err)
				}
				indexes = append(indexes, j)
			}
			m.buttons = append(m.buttons, indexes)
		case '{':
			for _, i := range strings.Split(e[1:len(e)-1], ",") {
				j, err := strconv.Atoi(i)
				if err != nil {
					panic(err)
				}
				m.joltage = append(m.joltage, j)
			}
		}
	}
	return m
}

func (m *Machine) getState(presses []int) []bool {
	var state []bool
	for range len(m.lights) {
		state = append(state, false)
	}
	for _, p := range presses {
		for _, b := range m.buttons[p] {
			state[b] = !state[b]
		}
	}
	return state
}

func increase(slice []int, maxValue int) bool {
	i := len(slice) - 1
	for {
		slice[i]++
		if slice[i] == maxValue {
			slice[i] = 0
			i--
		} else {
			return true
		}
		if i == -1 {
			return false
		}
	}
}

func generateSequences(length, maxValue int) func(yield func([]int) bool) {
	var slice []int
	for range length {
		slice = append(slice, 0)
	}
	return func(yield func([]int) bool) {
		for {
			if !yield(slice) {
				return
			}
			if !increase(slice, maxValue) {
				return
			}
		}
	}
}

func solveMachine(m Machine) int {
	l := 1
	for {
		for presses := range generateSequences(l, len(m.buttons)) {
			if slices.Equal(m.getState(presses), m.lights) {
				return l
			}
		}
		l++
	}
}

func Solve(lines []string) int {
	var s int
	for _, l := range lines {
		m := Parse(l)
		s += solveMachine(m)
	}
	return s
}
