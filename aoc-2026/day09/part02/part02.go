package part02

import (
	"fmt"

	p1 "github.com/trekawek/advent-of-code/aoc-2026/day09/part01"
)

func clone(f p1.Field) p1.Field {
	var g [][]rune
	for _, r := range f {
		g = append(g, append([]rune{}, r...))
	}
	return g
}

var opposites = []p1.Direction{
	p1.DirDown, p1.DirRight, p1.DirLeft, p1.DirUp,
}

func matches(f p1.Field, i, j int, p string) bool {
	s := []rune{
		f.Get(i-1, j),
		f.Get(i, j-1),
		f.Get(i, j+1),
		f.Get(i+1, j),
	}
	var open, closed []bool
	for k := range 4 {
		open = append(open, p1.IsOpen(s[k], opposites[k]))
		closed = append(closed, p1.IsClosed(s[k], opposites[k]))
	}

	for k := range 4 {
		if p[k] == 'O' {
			if s[k] != '.' && !open[k] {
				return false
			}
		}
		if p[k] == 'C' {
			if s[k] != '.' && !closed[k] {
				return false
			}
		}
	}
	return true
}

func getAllowedTiles(f p1.Field, i, j int) []rune {
	m := func(p string) bool {
		return matches(f, i, j, p)
	}
	var allowed []rune
	if m("OOCC") {
		allowed = append(allowed, 'J')
	}
	if m("OCOC") {
		allowed = append(allowed, 'L')
	}
	if m("OCCO") {
		allowed = append(allowed, '|')
	}
	if m("COOC") {
		allowed = append(allowed, '-')
	}
	if m("COCO") {
		allowed = append(allowed, '7')
	}
	if m("CCOO") {
		allowed = append(allowed, 'F')
	}
	return allowed
}

func findTileFunc(f p1.Field, p func(rune) bool) [][]int {
	var results [][]int
	for i := range len(f) {
		for j := range len(f[0]) {
			if p(f[i][j]) {
				results = append(results, []int{i, j})
			}
		}
	}
	return results
}

func color(f p1.Field, i, j int) bool {
	r := f[i][j]
	if r == '.' {
		return false
	}
	if r == '*' {
		return true
	}

	f[i][j] = '*'

	switch r {
	case 'F':
		return color(f, i, j+1) && color(f, i+1, j)

	case '7':
		return color(f, i, j-1) && color(f, i+1, j)

	case 'L':
		return color(f, i-1, j) && color(f, i, j+1)

	case 'J':
		return color(f, i-1, j) && color(f, i, j-1)

	case '|':
		return color(f, i-1, j) && color(f, i+1, j)

	case '-':
		return color(f, i, j-1) && color(f, i, j+1)
	}
	return false
}

func hasMultipleCircuits(f p1.Field) bool {
	tiles := findTileFunc(f, func(r rune) bool { return r != '#' && r != '.' })
	if tiles == nil {
		return false
	}
	f = clone(f)
	for _, t := range tiles {
		i := t[0]
		j := t[1]
		if f[i][j] == '*' {
			continue
		}
		if !color(f, i, j) {
			continue
		}
		separate := findTileFunc(f, func(r rune) bool { return r != '#' && r != '*' })
		if separate != nil {
			return true
		}
	}
	return false
}

func repair(f p1.Field) bool {
	if hasMultipleCircuits(f) {
		return false
	}

	dots := findTileFunc(f, func(r rune) bool { return r == '.' })
	if dots == nil {
		return true
	}
	i := dots[0][0]
	j := dots[0][1]

	for _, p := range getAllowedTiles(f, i, j) {
		f[i][j] = p
		if repair(f) {
			return true
		}
		f[i][j] = '.'
	}
	return false
}

func Solve(lines []string) int {
	f := p1.ToField(lines).Deduce()
	ok := repair(f)
	if !ok {
		fmt.Println("Can't find circuit")
		return -1
	}
	fmt.Println(f.String())
	return f.Cost()
}
