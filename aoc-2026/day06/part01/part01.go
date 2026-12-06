package part01

import (
	"strconv"
	"strings"
)

type vertex struct {
	id        int
	edges     []int
	extracted bool
}

func addEdge(m map[int]vertex, from int, to int) {
	v, ok := m[from]
	if !ok {
		v = vertex{id: from}
	}
	v.edges = append(v.edges, to)
	m[from] = v
}

func getVertices(lines []string) map[int]vertex {
	m := map[int]vertex{}
	for _, l := range lines {
		from, to := parseLine(l)
		for _, v := range to {
			addEdge(m, from, v)
			addEdge(m, v, from)
		}
	}
	return m
}

func extractAny(m map[int]vertex, minEdges int, maxEdges int) *vertex {
	for _, w := range m {
		if w.extracted {
			continue
		}
		if matches(w, minEdges, maxEdges) {
			w.extracted = true
			m[w.id] = w
			return &w
		}
	}
	return nil
}

func extractNeighbour(m map[int]vertex, v vertex, minEdges int, maxEdges int) *vertex {
	for _, i := range v.edges {
		w, ok := m[i]
		if w.extracted {
			continue
		}
		if ok && matches(w, minEdges, maxEdges) {
			w.extracted = true
			m[w.id] = w
			return &w
		}
	}
	return nil
}

func matches(v vertex, minEdges int, maxEdges int) bool {
	if len(v.edges) < minEdges {
		return false
	}
	if len(v.edges) > maxEdges {
		return false
	}
	return true
}

func parseLine(l string) (int, []int) {
	s := strings.Split(l, "-")

	from, _ := strconv.Atoi(s[0])
	var to []int
	for _, t := range strings.Split(s[1], ",") {
		i, _ := strconv.Atoi(t)
		to = append(to, i)
	}
	return from, to
}

func GetGrid(lines []string) [][]int {
	m := getVertices(lines)
	var grid [][]int

	var firstLine []int
	v := extractAny(m, 2, 2)
	var lastV vertex
	for v != nil {
		lastV = *v
		firstLine = append(firstLine, v.id)
		v = extractNeighbour(m, *v, 3, 3)
	}
	v = extractNeighbour(m, lastV, 2, 2)
	firstLine = append(firstLine, v.id)

	grid = append(grid, firstLine)
	gridSize := len(firstLine)
	for len(m) > gridSize {
		lastLine := grid[len(grid)-1]
		var newLine []int
		for _, v := range lastLine {
			w := extractNeighbour(m, m[v], 2, 4)
			if w == nil {
				break
			}
			newLine = append(newLine, w.id)
		}
		grid = append(grid, newLine)
		gridSize += len(newLine)
	}
	return grid
}

func Solve(lines []string) int {
	grid := GetGrid(lines)
	height := len(grid)
	width := len(grid[0])
	return grid[height/2][width/2]
}
