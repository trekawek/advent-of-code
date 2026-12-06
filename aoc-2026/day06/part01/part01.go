package part01

import (
	"strconv"
	"strings"
)

type Vertex struct {
	Id        int
	Edges     []int
	Extracted bool
}

func addEdge(m map[int]Vertex, from int, to int) {
	v, ok := m[from]
	if !ok {
		v = Vertex{Id: from}
	}
	v.Edges = append(v.Edges, to)
	m[from] = v
}

func GetVertices(lines []string) map[int]Vertex {
	m := map[int]Vertex{}
	for _, l := range lines {
		from, to := parseLine(l)
		for _, v := range to {
			addEdge(m, from, v)
			addEdge(m, v, from)
		}
	}
	return m
}

func ExtractAny(m map[int]Vertex, minEdges int, maxEdges int) *Vertex {
	for _, w := range m {
		if w.Extracted {
			continue
		}
		if w.Matches(minEdges, maxEdges) {
			w.Extracted = true
			m[w.Id] = w
			return &w
		}
	}
	return nil
}

func ExtractNeighbour(m map[int]Vertex, v Vertex, minEdges int, maxEdges int) *Vertex {
	for _, i := range v.Edges {
		w, ok := m[i]
		if w.Extracted {
			continue
		}
		if ok && w.Matches(minEdges, maxEdges) {
			w.Extracted = true
			m[w.Id] = w
			return &w
		}
	}
	return nil
}

func (v Vertex) Matches(minEdges int, maxEdges int) bool {
	if len(v.Edges) < minEdges {
		return false
	}
	if len(v.Edges) > maxEdges {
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

func getFirstLine(m map[int]Vertex) []int {
	var firstLine []int
	v := ExtractAny(m, 2, 2)
	var lastV Vertex
	for v != nil {
		lastV = *v
		firstLine = append(firstLine, v.Id)
		v = ExtractNeighbour(m, *v, 3, 3)
	}
	v = ExtractNeighbour(m, lastV, 2, 2)
	firstLine = append(firstLine, v.Id)
	return firstLine
}

func BuildGrid(m map[int]Vertex, firstLine []int) [][]int {
	var grid [][]int
	grid = append(grid, firstLine)
	gridSize := len(firstLine)
	for len(m) > gridSize {
		lastLine := grid[len(grid)-1]
		var newLine []int
		for _, v := range lastLine {
			w := ExtractNeighbour(m, m[v], 2, 4)
			if w == nil {
				break
			}
			newLine = append(newLine, w.Id)
		}
		grid = append(grid, newLine)
		gridSize += len(newLine)
	}
	return grid
}

func GetGrid(lines []string) [][]int {
	m := GetVertices(lines)
	firstLine := getFirstLine(m)
	return BuildGrid(m, firstLine)
}

func Solve(lines []string) int {
	grid := GetGrid(lines)
	height := len(grid)
	width := len(grid[0])
	return grid[height/2][width/2]
}
