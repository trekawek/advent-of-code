package part02

import (
	"fmt"
	"math"
	"slices"

	c "github.com/trekawek/advent-of-code/aoc-2026/day10/common"
)

type positionWithDirection struct {
	position  string
	direction rune
}

func fillDistances(f c.Field[rune], distances c.Field[int], p c.Position, dist int) {
	if distances.Get(p) <= dist {
		return
	}

	distances.Set(p, dist)

	for _, d := range c.Directions {
		v := c.DirectionMap[d]
		q := p.Plus(v)
		t := f.Get(q)
		if t == '#' {
			continue
		}

		fillDistances(f, distances, q, dist+1)
	}
}

func dist(ps c.PositionSet, distances []c.Field[int]) int {
	var maxD int
	for _, p := range ps.Slice() {
		found := false
		var maxForPos int
		for _, d := range distances {
			if d.Get(p) != math.MaxInt {
				found = true
				if d.Get(p) > maxForPos {
					maxForPos = d.Get(p)
				}
			}
		}
		if !found {
			panic("no path")
		}
		if maxForPos > maxD {
			maxD = maxForPos
		}
	}
	return maxD
}

func aStart(f c.Field[rune], distances []c.Field[int], start c.PositionSet, goal c.PositionSet) map[string]positionWithDirection {
	startKey := start.String()
	goalKey := goal.String()

	openSet := map[string]bool{}
	openSet[startKey] = true

	cameFrom := map[string]positionWithDirection{}

	gScore := map[string]int{}
	gScore[startKey] = 0

	fScore := map[string]int{}
	fScore[startKey] = dist(start, distances)

	for len(openSet) > 0 {
		var currentKey string
		minScore := math.MaxInt32
		for key := range openSet {
			if fScore[key] < minScore {
				minScore = fScore[key]
				currentKey = key
			}
		}

		if currentKey == goalKey {
			return cameFrom
		}
		delete(openSet, currentKey)

		current := c.SetFromString(currentKey)

		for _, d := range c.Directions {
			v := c.DirectionMap[d]
			var qs []c.Position

			var moved int
			for _, p := range current.Slice() {
				q := p.Plus(v)
				t := f.Get(q)
				if t == '#' {
					qs = append(qs, p)
				} else {
					qs = append(qs, q)
					moved++
				}
			}

			neighbour := *c.NewSet(qs)
			// two robots on the same position
			if len(neighbour.UniqueSlice()) < len(qs) {
				continue
			}
			// robots not moved at all
			if c.Equal(neighbour, *current) {
				continue
			}

			tentativeGScore := gScore[currentKey] + 1

			neighbourKey := neighbour.String()
			gScoreNeighbour, ok := gScore[neighbourKey]
			if !ok || tentativeGScore < gScoreNeighbour {
				cameFrom[neighbourKey] = positionWithDirection{current.String(), d}
				gScore[neighbourKey] = tentativeGScore
				fScore[neighbourKey] = tentativeGScore + dist(neighbour, distances)
				openSet[neighbourKey] = true
			}
		}
	}

	return nil
}

func reconstructPath(cameFrom map[string]positionWithDirection, current string) string {
	var path []rune
	for true {
		e := cameFrom[current]
		current = e.position
		if current == "" {
			break
		}
		path = append(path, e.direction)
	}
	slices.Reverse(path)
	return string(path)
}

func getPath(f c.Field[rune]) string {
	var robots []c.Position
	var shelters []c.Position
	var distances []c.Field[int]

	for i, r := range f {
		for j, t := range r {
			if t == '@' {
				p := c.NewPosition(i, j)
				robots = append(robots, p)
			}
			if t == 'S' {
				p := c.NewPosition(i, j)
				shelters = append(shelters, p)

				dist := c.NewField(f.Height(), f.Width(), math.MaxInt)
				fillDistances(f, dist, p, 0)
				distances = append(distances, dist)
			}
		}
	}

	robotSet := c.NewSet(robots)
	shelterSet := c.NewSet(shelters)

	cameFromMap := aStart(f, distances, *robotSet, *shelterSet)
	return reconstructPath(cameFromMap, shelterSet.String())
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
	for i, f := range fields {
		fmt.Printf("Solving field %d\n", i)
		path := getPath(f)
		fmt.Printf("Solved: %s (%d)\n", path, len(path))
		result *= len(path)
	}

	return result
}
