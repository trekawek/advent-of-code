package part01

import (
	"slices"
	"strconv"
	"strings"
)

type Spec struct {
	Seed  string
	Start int
	Len   int
}

func ParseSpec(lines []string) Spec {
	spec := Spec{}
	for _, l := range lines {
		k := strings.Split(l, ": ")
		switch k[0] {
		case "Seed":
			spec.Seed = k[1]
		case "Password start":
			i, _ := strconv.Atoi(k[1])
			spec.Start = i
		case "Password length":
			i, _ := strconv.Atoi(k[1])
			spec.Len = i
		}
	}
	return spec
}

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
	spec := ParseSpec(lines)
	s := generate(spec.Seed, spec.Start+spec.Len)
	return s[spec.Start-1 : spec.Start+spec.Len-1]
}
