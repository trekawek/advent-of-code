package part02

import (
	"math"
	"strings"

	"github.com/trekawek/advent-of-code/aoc-2026/day08/part01"
)

func getC(seed string, p int) (rune, int) {
	if p < len(seed) {
		return []rune(seed)[p], -1
	}
	q := p - len(seed)

	// n*(n+1) / 2 = p
	// n^2+n = 2p
	// n^2+n-2p=0

	d := float64(1 + 8*q)
	n := int((math.Sqrt(d) - 1) / 2) // step
	i := q - n*(n+1)/2               // index in step

	return getC(seed, n*2-i)
}

func Solve(lines []string) string {
	spec := part01.ParseSpec(lines)
	spec.Start += 100000000000000
	b := strings.Builder{}
	for i := range spec.Len {
		c, _ := getC(spec.Seed, spec.Start-1+i)
		b.WriteRune(c)
	}
	return b.String()
}
