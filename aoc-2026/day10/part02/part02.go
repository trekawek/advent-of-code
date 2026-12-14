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

func aStart(f c.Field, start c.PositionSet, goal c.PositionSet) map[string]positionWithDirection {
	startKey := start.String()
	goalKey := goal.String()

	openSet := map[string]bool{}
	openSet[startKey] = true

	cameFrom := map[string]positionWithDirection{}

	gScore := map[string]int{}
	gScore[startKey] = 0

	fScore := map[string]int{}
	fScore[startKey] = start.Dist(goal)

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

		fmt.Println(currentKey)

		current := c.SetFromString(currentKey)

		for _, d := range c.Directions {
			v := c.DirectionMap[d]
			var qs []c.Position
			for _, p := range current.Slice() {
				q := p.Plus(v)
				t := f.Get(q)
				if t == '#' {
					qs = append(qs, p)
				} else {
					qs = append(qs, q)
				}
			}

			neighbour := *c.NewSet(qs)
			// two robots on the same position
			if len(neighbour.Slice()) < len(qs) {
				continue
			}
			// robots not moved at all
			if c.Equal(neighbour, *current) {
				continue
			}

			tentativeGScore := gScore[currentKey] + len(neighbour.Slice())

			neighbourKey := neighbour.String()
			gScoreNeighbour, ok := gScore[neighbourKey]
			if !ok || tentativeGScore < gScoreNeighbour {
				cameFrom[neighbourKey] = positionWithDirection{current.String(), d}
				gScore[neighbourKey] = tentativeGScore
				fScore[neighbourKey] = tentativeGScore + (neighbour.Dist(goal))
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

	cameFromMap := aStart(f, *robotSet, *shelterSet)
	return reconstructPath(cameFromMap, shelterSet.String())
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
