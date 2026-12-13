package part02

import (
	c "github.com/trekawek/advent-of-code/aoc-2026/day10/common"
)

func process(f c.Field, e c.PositionSet, target c.PositionSet, paths map[string]string) []c.PositionSet {
	var queue []c.PositionSet
	for _, d := range c.Directions {
		v := c.DirectionMap[d]
		var qs []c.Position
		for _, p := range e.Slice() {
			q := p.Plus(v)
			t := f.Get(q)
			if t == '#' {
				qs = append(qs, p)
			} else {
				qs = append(qs, q)
			}
		}

		g := *c.NewSet(qs)
		// two robots on the same position
		if len(g.Slice()) < len(qs) {
			continue
		}
		// robots not moved at all
		if c.Equal(e, g) {
			continue
		}
		// we already know a shorter way here
		gKey := g.String()
		prevPath, ok := paths[gKey]
		path := paths[e.String()] + string(d)
		if ok && len(prevPath) < len(path) {
			continue
		}
		paths[gKey] = path

		// don't go any further, we're at the shelter already
		if c.Equal(g, target) {
			continue
		}

		// proceed
		queue = append(queue, g)
	}
	return queue
}

func findDistBfs(f c.Field, robots c.PositionSet, shelters c.PositionSet) map[string]string {
	paths := map[string]string{}
	paths[robots.String()] = ""

	var queue []c.PositionSet
	queue = append(queue, robots)

	updated := true
	for updated {
		updated = false
		if len(queue) > 0 {
			e := queue[0]
			queue = queue[1:]
			queue = append(queue, process(f, e, shelters, paths)...)
			updated = true
		}
	}
	return paths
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

	dist := findDistBfs(f, *robotSet, *shelterSet)

	result, ok := dist[shelterSet.String()]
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
