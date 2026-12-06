package part02

import (
	"fmt"

	"github.com/trekawek/advent-of-code/aoc-2026/day06/part01"
)

func findV(grid [][]int, id int) (int, int) {
	for y, line := range grid {
		for x, v := range line {
			if v == id {
				return x, y
			}
		}
	}
	return 0, 0
}

func resetMap(m map[int]part01.Vertex) {
	for id, v := range m {
		v.Extracted = false
		m[id] = v
	}
}

func buildFirstLine(m map[int]part01.Vertex, v1, v2 *part01.Vertex) []int {
	firstLine := []int{v1.Id}

	v1.Extracted = true
	v2.Extracted = true
	m[v1.Id] = *v1
	m[v2.Id] = *v2

	var lastV part01.Vertex
	v := v2
	for v != nil {
		firstLine = append(firstLine, v.Id)
		lastV = *v
		v = part01.ExtractNeighbour(m, *v, 3, 3)
	}
	v = part01.ExtractNeighbour(m, lastV, 2, 2)
	firstLine = append(firstLine, v.Id)
	return firstLine
}

type Coords struct {
	id int
	x  int
	y  int
}

func NewCords(id, x, y int) Coords {
	return Coords{id, x, y}
}

func getOffsets(grid [][]int, c Coords) (int, int) {
	x, y := findV(grid, c.id)
	return c.x - x, c.y - y
}

func validateGridCandidate(grid [][]int, expected []Coords) bool {
	offsetX, offsetY := getOffsets(grid, expected[0])
	for _, e := range expected {
		x, y := findV(grid, e.id)
		if x+offsetX != e.x || y+offsetY != e.y {
			return false
		}
	}
	return true
}

func findGrid(lines []string, coords []Coords) [][]int {
	var grid [][]int
	m := part01.GetVertices(lines)

	for _, v := range m {
		if v.Matches(2, 2) {
			for _, i := range v.Edges {
				resetMap(m)

				w := m[i]
				firstLine := buildFirstLine(m, &v, &w)
				grid = part01.BuildGrid(m, firstLine)

				if validateGridCandidate(grid, coords) {
					return grid
				}

				grid = nil
			}
		}
	}
	return nil
}

func Solve(lines []string, id int, coords []Coords) string {
	grid := findGrid(lines, coords)
	if grid != nil {
		x, y := findV(grid, id)
		offsetX, offsetY := getOffsets(grid, coords[0])
		return fmt.Sprintf("%d,%d", x+offsetX, y+offsetY)
	}
	return "?"
}
