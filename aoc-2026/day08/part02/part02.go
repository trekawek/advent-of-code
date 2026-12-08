package part02

import (
	"slices"

	"github.com/trekawek/advent-of-code/aoc-2026/day08/part01"
)

func generate(seed string, minLength int) string {
	b := []rune(seed)
	i := 0
	for len(b) < minLength {
		s := slices.Clone(b[i : i*2+1])
		slices.Reverse(s)
		b = append(b, s...)
		i++
	}
	return string(b)
}

func Solve(lines []string) string {
	spec := part01.ParseSpec(lines)
	spec.Start += 100000000000000
	s := generate(spec.Seed, spec.Start+spec.Len)
	return s[spec.Start-1 : spec.Start+spec.Len-1]
}
