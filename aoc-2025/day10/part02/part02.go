package part02

import (
	"fmt"
	"slices"

	"github.com/trekawek/advent-of-code/aoc-2025/day10/part01"
	"gonum.org/v1/gonum/mat"
	"gonum.org/v1/gonum/optimize/convex/lp"
)

func solveMachine(m part01.Machine) int {
	var matrix []float64
	for i := range m.Joltage {
		for _, b := range m.Buttons {
			var v float64
			if slices.Contains(b, i) {
				v = 1
			}
			matrix = append(matrix, v)
		}
	}

	A := mat.NewDense(len(m.Joltage), len(m.Buttons), matrix)
	fmt.Println(mat.Formatted(A))

	var b []float64
	for _, j := range m.Joltage {
		b = append(b, float64(j))
	}

	var c []float64
	for range len(m.Buttons) {
		c = append(c, 1)
	}

	opt, _, err := lp.Simplex(c, A, b, 0, nil)
	if err != nil {
		panic(err)
	}

	return int(opt)
}

func Solve(lines []string) int {
	var s int
	for i, l := range lines {
		fmt.Printf("### Machine %d ###\n", i)
		m := part01.Parse(l)
		p := solveMachine(m)
		fmt.Printf("Result: %d\n\n", p)
		s += p
	}
	return s
}
