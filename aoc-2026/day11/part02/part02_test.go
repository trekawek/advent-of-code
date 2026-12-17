package part02

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/trekawek/advent-of-code/aoc-2026/day11/common"
)

func TestSolve(t *testing.T) {
	input := `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`
	got := Solve(strings.Split(input, "\n"), 2026)
	want := len([]int{412, 415, 416, 421, 422, 423, 424, 429, 430, 433, 438, 441, 442, 447,
		448, 449, 450, 455, 456, 459, 460, 463, 464, 469, 470, 471, 472, 477,
		478, 481, 486, 489, 490, 495, 496, 497, 498, 503, 504, 507})

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestXMinusAccRange(t *testing.T) {
	ins := common.ParseInstructions([]string{"acc = 4765 - acc if acc < 2382"})[0]
	input := *common.NewRange(nil, intPointer(2380))
	got := ins.EvalRange(input)[0]
	want := *common.NewRange(intPointer(2385), nil)
	if !common.Equals(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func toRanges(values [][]int) []common.Range {
	var ranges []common.Range
	for _, i := range values {
		var f, t *int
		if i[0] != math.MinInt {
			f = &i[0]
		}
		if i[1] != math.MaxInt {
			t = &i[1]
		}
		ranges = append(ranges, *common.NewRange(f, t))
	}
	return ranges
}

func TestCompact(t *testing.T) {
	input := [][]int{{2385, 2385}, {2385, 2386}, {2385, 2385}, {2387, 2388}, {2385, 2385}, {2385, 2388}, {2385, 2388}, {2385, math.MaxInt}, {2385, 2386}}
	freqs := []int{8, 8, 2, 8, 8, 8, 2, 2, 2}

	_, gotFreq := compactRanges(toRanges(input), freqs)

	//wantRanges := [][]int{{2385, 2385}, {2385, 2386}, {2387, 2388}, {2385, 2388}, {2385, math.MaxInt}}
	wantFreqs := []int{18, 10, 8, 10, 2}

	if !slices.Equal(gotFreq, wantFreqs) {
		t.Errorf("got %v, want %v", gotFreq, wantFreqs)
	}
}

func intPointer(i int) *int {
	return &i
}

func TestSolve2(t *testing.T) {
	lines := `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`
	program := common.ParseInstructions(strings.Split(lines, "\n"))

	accs := []int{412, 415, 416, 421, 422, 423, 424, 429, 430, 433, 438, 441, 442, 447,
		448, 449, 450, 455, 456, 459, 460, 463, 464, 469, 470, 471, 472, 477,
		478, 481, 486, 489, 490, 495, 496, 497, 498, 503, 504, 507}
	ranges := []common.Range{{}}

	for i, ins := range program {
		var newAccs []int
		for _, acc := range accs {
			newAccs = append(newAccs, ins.Eval(acc))
		}

		var newRanges []common.Range
		for _, r := range ranges {
			newRanges = append(newRanges, ins.EvalRange(r)...)
		}

		slices.SortFunc(newRanges, common.Compare)
		ranges = newRanges
		accs = newAccs
		sort.Ints(accs)

		expectedCounts := map[int]int{}
		for _, acc := range accs {
			expectedCounts[acc]++
		}

		actualCounts := map[int]int{}
		for acc := range expectedCounts {
			for _, r := range ranges {
				if r.Includes(acc) {
					actualCounts[acc]++
				}
			}
		}

		fmt.Printf("step %d\n", i)
		fmt.Println(ranges)
		fmt.Println(actualCounts)

		if !maps.Equal(expectedCounts, actualCounts) {
			keys := slices.Sorted(maps.Keys(expectedCounts))
			for _, acc := range keys {
				if expectedCounts[acc] != actualCounts[acc] {
					t.Errorf("got %d, want %d for %d at %d", actualCounts[acc], expectedCounts[acc], acc, i)
				}
			}
			return
		}
	}
}
