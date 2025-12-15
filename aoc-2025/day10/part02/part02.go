package part02

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/trekawek/advent-of-code/aoc-2025/day10/part01"
)

func chooseJoltageIndex(joltage []int) int {
	r := 0
	minJoltage := math.MaxInt
	for i, j := range joltage {
		if j == 0 {
			continue
		}
		if j < minJoltage {
			r = i
			minJoltage = j
		}
	}
	return r
}

func combinations(maxs []int, sum int) func(yield func([]int) bool) {
	if len(maxs) == 1 {
		return func(yield func([]int) bool) {
			if maxs[0] >= sum {
				yield([]int{sum})
			}
		}
	}

	return func(yield func([]int) bool) {
		r := slices.Repeat([]int{0}, len(maxs))
		for i := range maxs[0] + 1 {
			r[0] = i
			if i < sum {
				for combs := range combinations(maxs[1:], sum-i) {
					for j, c := range combs {
						r[1+j] = c
					}
					if !yield(r) {
						return
					}
				}
			} else if i == sum {
				for j := range len(r) - 1 {
					r[j+1] = 0
				}
				if !yield(r) {
					return
				}
			} else {
				return
			}
		}
	}
}

func isZero(joltage []int) bool {
	for _, j := range joltage {
		if j != 0 {
			return false
		}
	}
	return true
}

func solveMachine(m part01.Machine, joltage []int) int {
	//fmt.Printf("joltage: %v\n", joltage)
	i := chooseJoltageIndex(joltage)
	j := joltage[i]
	//fmt.Printf("chosen index i = %d j = %d\n", i, j)

	var buttonIds []int
	var maxs []int
	for bi, wires := range m.Buttons {
		if slices.Contains(wires, i) {
			buttonIds = append(buttonIds, bi)

			var max int = math.MaxInt
			for _, w := range wires {
				max = min(max, joltage[w])
			}
			maxs = append(maxs, max)
		}
	}

	//fmt.Printf("buttonIds = %v\n", buttonIds)
	//fmt.Printf("maxs = %v\n", maxs)

	minPresses := math.MaxInt
	for comb := range combinations(maxs, j) {
		//fmt.Printf("comb: %v\n", comb)

		var newJoltage []int
		newJoltage = append(newJoltage, joltage...)

		var sum int
		for bi, presses := range comb {
			for _, wire := range m.Buttons[buttonIds[bi]] {
				newJoltage[wire] -= presses
			}
			sum += presses
		}

		//fmt.Printf("new joltage: %v\n", newJoltage)
		//fmt.Printf("presses: %d\n", sum)

		if isZero(newJoltage) {
			minPresses = min(minPresses, sum)
		} else {
			r := solveMachine(m, newJoltage)
			if r < math.MaxInt {
				minPresses = min(minPresses, sum+r)
			}
		}
	}
	return minPresses
}

func Solve(lines []string) int {

	var s int32
	var mu sync.Mutex
	jobs := map[int]bool{}
	wg := sync.WaitGroup{}
	for i, l := range lines {
		mu.Lock()
		jobs[i] = true
		mu.Unlock()

		m := part01.Parse(l)
		wg.Add(1)
		go func(i int) {
			p := solveMachine(m, m.Joltage)
			atomic.AddInt32(&s, int32(p))
			wg.Done()
			fmt.Printf("%s Machine %d %v %v result: %d\n\n", time.Now().Format(time.RFC3339), i, m.Buttons, m.Joltage, p)

			mu.Lock()
			delete(jobs, i)
			remaining := slices.Collect(maps.Keys(jobs))
			mu.Unlock()

			slices.Sort(remaining)
			fmt.Printf("Remaining: %v\n\n", remaining)
		}(i)
	}
	wg.Wait()
	return int(s)
}
