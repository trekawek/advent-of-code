package part02

import (
	"fmt"
	"slices"

	"github.com/trekawek/advent-of-code/aoc-2026/day11/common"
)

func compactRanges(ranges []common.Range, freqs []int) ([]common.Range, []int) {
	var cRanges []common.Range
	var cFreqs []int

	for j, r := range ranges {
		k := slices.IndexFunc(cRanges, func(q common.Range) bool {
			return common.Equals(q, r)
		})
		if k == -1 {
			cRanges = append(cRanges, r)
			cFreqs = append(cFreqs, freqs[j])
		} else {
			cFreqs[k] += freqs[j]
		}
	}

	return cRanges, cFreqs
}

func sum(s []int) int {
	t := 0
	for _, i := range s {
		t += i
	}
	return t
}

func execute(program []common.Ins) ([]common.Range, []int) {
	ranges := []common.Range{{}}
	freqs := []int{1}
	for k, i := range program {
		var newRanges []common.Range
		var newFreqs []int
		for j, r := range ranges {
			q := i.EvalRange(r)
			newRanges = append(newRanges, q...)
			newFreqs = append(newFreqs, slices.Repeat([]int{freqs[j]}, len(q))...)
		}
		ranges = newRanges
		freqs = newFreqs

		sumBefore := sum(freqs)
		ranges, freqs = compactRanges(ranges, freqs)
		sumAfter := sum(freqs)
		if sumBefore != sumAfter {
			fmt.Println(newRanges)
			fmt.Println(newFreqs)
			fmt.Println(ranges)
			fmt.Println(freqs)
			panic("compaction changed freq sum")
		}

		fmt.Printf("after %d: %d\n", k, sum(freqs))
	}
	return ranges, freqs
}

func Solve(lines []string, expected int) int {
	program := common.ParseInstructions(lines)
	ranges, freqs := execute(program)

	var result int
	for i, r := range ranges {
		if r.Includes(expected) {
			result += freqs[i]
		}
	}
	return result
}
