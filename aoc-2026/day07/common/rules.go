package common

import (
	"regexp"
	"strconv"
)

var absLocPattern = regexp.MustCompile(`([A-Z]+) is at (\d+),(\d+)`)

var relLocPattern = regexp.MustCompile(`([A-Z]+) is ([+\-0-9]+),\+?([+\-0-9]+) from ([A-Z]+)`)

var midLocPattern = regexp.MustCompile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)

type absLoc struct {
	id   string
	x, y int
}

type relLoc struct {
	id         string
	relX, relY int
	from       string
	x, y       int
}

type midLoc struct {
	id           string
	from1, from2 string
	x, y         int
}

type Loc interface {
	GetId() string
	GetLocation(m map[string]Loc) (int, int)
}

func (l *absLoc) GetId() string {
	return l.id
}

func (l *absLoc) GetLocation(m map[string]Loc) (int, int) {
	return l.x, l.y
}

func (l *relLoc) GetId() string {
	return l.id
}

func (l *relLoc) GetLocation(m map[string]Loc) (int, int) {
	if l.x == -1 {
		x, y := m[l.from].GetLocation(m)
		l.x = x + l.relX
		l.y = y + l.relY
	}
	return l.x, l.y
}

func (l *midLoc) GetId() string {
	return l.id
}

func (l *midLoc) GetLocation(m map[string]Loc) (int, int) {
	if l.x == -1 {
		x1, y1 := m[l.from1].GetLocation(m)
		x2, y2 := m[l.from2].GetLocation(m)
		l.x = (x1 + x2) / 2
		l.y = (y1 + y2) / 2
	}
	return l.x, l.y
}

func parseLocation(s string) Loc {
	if g := absLocPattern.FindStringSubmatch(s); g != nil {
		x := atoi(g[2])
		y := atoi(g[3])
		return &absLoc{g[1], x, y}
	}
	if g := relLocPattern.FindStringSubmatch(s); g != nil {
		relX := atoi(g[2])
		relY := atoi(g[3])
		return &relLoc{g[1], relX, relY, g[4], -1, -1}
	}
	if g := midLocPattern.FindStringSubmatch(s); g != nil {
		return &midLoc{g[1], g[2], g[3], -1, -1}
	}
	panic("Can't parse " + s)
}

func ParseLocations(lines []string) map[string]Loc {
	m := map[string]Loc{}
	for _, l := range lines {
		k := parseLocation(l)
		m[k.GetId()] = k
	}
	return m
}

func atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}
