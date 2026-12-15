package part01

import (
	"fmt"

	c "github.com/trekawek/advent-of-code/aoc-2026/day10/common"
)

func getPath(f c.Field[rune], p c.Position, path []rune) (string, c.Position) {
	if f.Get(p) == 'S' {
		return string(path), p
	}

	var minPath string
	var minTargetPos c.Position

	for _, d := range c.Directions {
		v := c.DirectionMap[d]
		q := p.Plus(v)
		t := f.Get(q)
		if t == '@' || t == '#' || t == '+' {
			continue
		}

		if t == '.' {
			f.Set(q, '+')
		}
		path = append(path, d)

		foundPath, targetPosition := getPath(f, q, path)
		if foundPath != "" {
			if minPath == "" || len(foundPath) < len(minPath) {
				minPath = foundPath
				minTargetPos = targetPosition
			}
		}

		path = path[0 : len(path)-1]
		f.Set(q, t)
	}
	return minPath, minTargetPos
}

func GetPaths(f c.Field[rune]) []string {
	var paths []string
	var robots []c.Position

	for i, r := range f {
		for j, t := range r {
			if t == '@' {
				robots = append(robots, c.NewPosition(i, j))
			}
		}
	}

	for _, r := range robots {
		path, targetPos := getPath(f, r, nil)
		if path == "" {
			fmt.Println(c.String(f))
			panic(fmt.Sprintf("Can't find path for %s", r.String()))
		}
		f.Set(r, '.')
		f.Set(targetPos, '@')
		paths = append(paths, path)
	}
	return paths
}

func Cost(f c.Field[rune]) int {
	sum := 0
	for _, p := range GetPaths(f) {
		sum += len(p)
	}
	return sum
}

func Solve(lines []string) int {
	var fields []c.Field[rune]
	var s []string
	for _, l := range lines {
		if l == "" {
			fields = append(fields, c.ToField(s))
			s = nil
		}
		s = append(s, l)
	}
	if len(s) > 0 {
		fields = append(fields, c.ToField(s))
	}

	result := 1
	for _, f := range fields {
		result *= Cost(f)
	}

	return result
}
