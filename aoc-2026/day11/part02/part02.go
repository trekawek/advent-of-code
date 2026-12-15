package part02

import (
	"fmt"
	"slices"

	"github.com/trekawek/advent-of-code/aoc-2026/day11/common"
)

func executeReverse(program []common.Ins, expected int) []int {
	reversedProgram := slices.Clone(program)
	slices.Reverse(reversedProgram)

	input := []int{expected}
	var results []int
	for k, i := range reversedProgram {
		results = nil
		for _, v := range input {
			results = append(results, i.EvalReverse(v)...)
		}
		slices.Sort(results)
		input = slices.Compact(results)

		fmt.Printf("Step %d / %d. Result size: %d\n", k, len(reversedProgram), len(results))
	}
	return results
}

func cleanup(program []common.Ins, candidates []int, expected int) []int {
	var results []int
	for _, i := range candidates {
		if execute(program, i) == expected {
			results = append(results, i)
		}
	}
	return results
}

func execute(program []common.Ins, acc int) int {
	for _, i := range program {
		acc = i.Eval(acc)
	}
	return acc
}

func Solve(lines []string, expected int) []int {
	program := common.ParseInstructions(lines)
	results := executeReverse(program, expected)
	return cleanup(program, results, expected)
}
