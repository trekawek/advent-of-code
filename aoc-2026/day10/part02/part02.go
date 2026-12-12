package part02

import (
	c "github.com/trekawek/advent-of-code/aoc-2026/day10/common"
)

func findDist(f c.Field, robots c.PositionSet, shelters c.PositionSet, path string, visited map[string]string) {
	vKey := robots.String()
	prevDist, ok := visited[vKey]
	if ok && len(path) >= len(prevDist) {
		return
	}
	visited[vKey] = path

	if c.Equal(robots, shelters) {
		return
	}

	for _, d := range c.Directions {
		v := c.DirectionMap[d]
		var qs []c.Position
		for _, p := range robots.Slice() {
			q := p.Plus(v)
			t := f.Get(q)
			if t == '#' {
				qs = append(qs, p)
			} else {
				qs = append(qs, q)
			}
		}
		movedRobots := c.NewSet(qs)
		if len(movedRobots.Slice()) < len(qs) {
			continue
		}
		if c.Equal(*movedRobots, robots) {
			continue
		}

		findDist(f, *movedRobots, shelters, path+string(d), visited)
	}
}

func getPath(f c.Field) string {
	var robots []c.Position
	var shelters []c.Position

	for i, r := range f {
		for j, t := range r {
			if t == '@' {
				robots = append(robots, c.NewPosition(i, j))
			}
			if t == 'S' {
				shelters = append(shelters, c.NewPosition(i, j))
			}
		}
	}

	robotSet := c.NewSet(robots)
	shelterSet := c.NewSet(shelters)

	dist := map[string]string{}
	findDist(f, *robotSet, *shelterSet, "", dist)

	shelterKey := shelterSet.String()
	result, ok := dist[shelterKey]
	if !ok {
		return ""
	}
	return result
}

func Solve(lines []string) int {
	var fields []c.Field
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
		result *= len(getPath(f))
	}

	return result
}
