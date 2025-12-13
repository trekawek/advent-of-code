package part01

import (
	"slices"
	"strconv"
	"strings"
)

type Machine struct {
	Lights  []bool
	Buttons [][]int
	Joltage []int
}

func Parse(str string) Machine {
	var m Machine = Machine{}
	for _, e := range strings.Split(str, " ") {
		switch e[0] {
		case '[':
			for _, l := range e[1 : len(e)-1] {
				m.Lights = append(m.Lights, l == '#')
			}
		case '(':
			var indexes []int
			for _, i := range strings.Split(e[1:len(e)-1], ",") {
				if i == "" {
					continue
				}
				j, err := strconv.Atoi(i)
				if err != nil {
					panic(err)
				}
				indexes = append(indexes, j)
			}
			m.Buttons = append(m.Buttons, indexes)
		case '{':
			for _, i := range strings.Split(e[1:len(e)-1], ",") {
				j, err := strconv.Atoi(i)
				if err != nil {
					panic(err)
				}
				m.Joltage = append(m.Joltage, j)
			}
		}
	}
	return m
}

func (m *Machine) getLightState(presses []int) []bool {
	var state []bool
	for range len(m.Lights) {
		state = append(state, false)
	}
	for _, p := range presses {
		for _, b := range m.Buttons[p] {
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

func GenerateSequences(length, maxValue int) func(yield func([]int) bool) {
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
		for presses := range GenerateSequences(l, len(m.Buttons)) {
			if slices.Equal(m.getLightState(presses), m.Lights) {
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
