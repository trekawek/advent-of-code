package part02

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/trekawek/advent-of-code/aoc-2025/day10/part01"
)

type Solver struct {
	machine part01.Machine
	cache   map[string]int
}

func key(bid int, joltage []int) string {
	b := strings.Builder{}
	b.WriteString(strconv.Itoa(bid))
	for _, j := range joltage {
		b.WriteRune('_')
		b.WriteString(strconv.Itoa(j))
	}
	return b.String()
}

func (s *Solver) Solve() int {
	return s.backtrace(0, s.machine.Joltage)
}

func isZero(joltage []int) bool {
	for _, j := range joltage {
		if j != 0 {
			return false
		}
	}
	return true
}

func isNegative(joltage []int) bool {
	for _, j := range joltage {
		if j < 0 {
			return true
		}
	}
	return false
}

func (s *Solver) backtrace(bid int, joltage []int) int {
	k := key(bid, joltage)
	if v, ok := s.cache[k]; ok {
		return v
	}

	if bid >= len(s.machine.Buttons) {
		return math.MaxInt
	}

	button := s.machine.Buttons[bid]
	newJoltage := append([]int{}, joltage...)

	presses := 0
	minPresses := math.MaxInt
	for {
		if isZero(newJoltage) {
			minPresses = min(minPresses, presses)
			break
		}
		if isNegative(newJoltage) {
			break
		}
		result := s.backtrace(bid+1, newJoltage)
		if result != math.MaxInt {
			minPresses = min(minPresses, presses+result)
		}
		for _, i := range button {
			newJoltage[i]--
		}
		presses++
	}

	s.cache[k] = minPresses
	return minPresses
}

func Solve(lines []string) int {
	var s int
	for i, l := range lines {
		m := part01.Parse(l)
		solver := Solver{
			machine: m,
			cache:   map[string]int{},
		}

		fmt.Printf("Machine %d %v %v\n", i, m.Buttons, m.Joltage)
		p := solver.Solve()
		fmt.Printf("Result: %d\n", p)
		s += p
	}
	return int(s)
}
