package main

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/trekawek/advent-of-code/aoc-2026/utils"
)

type kv struct {
	k int
	v int
}

func main() {
	lines := utils.ReadAllLines("input.txt")
	freq := map[int]int{}
	for _, l := range lines {
		i, _ := strconv.Atoi(l)
		freq[i]++
	}

	var sli []kv
	for k, v := range freq {
		sli = append(sli, kv{k, v})
	}

	slices.SortFunc(sli, func(a kv, b kv) int {
		return b.v - a.v
	})

	fmt.Printf("%d\n", sli[0].k*sli[1].k*sli[2].k)

	l := len(sli)
	fmt.Printf("%d\n", sli[l-1].k*sli[l-2].k*sli[l-3].k)
}
