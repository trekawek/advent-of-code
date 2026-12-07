package common

import (
	"fmt"
	"regexp"
	"strconv"
)

var absLocPattern = regexp.MustCompile(`([A-Z]+) is at (\d+),(\d+)`)

var relLocPattern = regexp.MustCompile(`([A-Z]+) is ([+\-0-9]+),\+?([+\-0-9]+) from ([A-Z]+)`)

var midLocPattern = regexp.MustCompile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)

type Pos struct {
	X, Y int
}

func (p *Pos) Plus(q Pos) *Pos {
	return &Pos{
		p.X + q.X, p.Y + q.Y,
	}
}

func (p *Pos) Minus(q Pos) *Pos {
	return &Pos{
		p.X - q.X, p.Y - q.Y,
	}
}

func (p *Pos) Times(i int) *Pos {
	return &Pos{
		p.X * i, p.Y * i,
	}
}

func (p *Pos) Divide(i int) *Pos {
	return &Pos{
		p.X / i, p.Y / i,
	}
}

func (p *Pos) String() string {
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}

// X is at 123,456
type absLoc struct {
	x   string
	pos Pos
}

// Y is -2,+8 from X
type relLoc struct {
	y      string
	x      string
	offset Pos
}

// Z is between X and Y
type midLoc struct {
	z    string
	x, y string
}

type Loc interface {
	Eval(ps map[string]Pos) bool
}

// X = pos
func (l *absLoc) Eval(ps map[string]Pos) bool {
	if _, ok := ps[l.x]; ok {
		return false
	}
	ps[l.x] = l.pos
	return true
}

// Y = X + offset
// X = Y - offset
func (l *relLoc) Eval(ps map[string]Pos) bool {
	px, ox := ps[l.x]
	py, oy := ps[l.y]
	if !ox && oy {
		ps[l.x] = *py.Minus(l.offset)
		return true
	}
	if ox && !oy {
		ps[l.y] = *px.Plus(l.offset)
		return true
	}
	return false
}

// Z = (X + Y) / 2
// 2 * Z = X + Y
// X = 2 * Z - Y
// Y = 2 * Z - X
func (l *midLoc) Eval(ps map[string]Pos) bool {
	px, ox := ps[l.x]
	py, oy := ps[l.y]
	pz, oz := ps[l.z]
	if ox && oy && !oz {
		ps[l.z] = *px.Plus(py).Divide(2)
		return true
	}
	if !ox && oy && oz {
		ps[l.x] = *pz.Times(2).Minus(py)
		return true
	}
	if ox && !oy && oz {
		ps[l.y] = *pz.Times(2).Minus(px)
		return true
	}
	return false
}

func parseLocation(s string) Loc {
	if g := absLocPattern.FindStringSubmatch(s); g != nil {
		x := atoi(g[2])
		y := atoi(g[3])
		return &absLoc{g[1], Pos{x, y}}
	}
	if g := relLocPattern.FindStringSubmatch(s); g != nil {
		relX := atoi(g[2])
		relY := atoi(g[3])
		return &relLoc{g[1], g[4], Pos{relX, relY}}
	}
	if g := midLocPattern.FindStringSubmatch(s); g != nil {
		return &midLoc{g[1], g[2], g[3]}
	}
	panic("Can't parse " + s)
}

func ParseLocations(lines []string) ([]Loc, map[string]Pos) {
	var locs []Loc
	for _, l := range lines {
		k := parseLocation(l)
		locs = append(locs, k)
	}

	ps := map[string]Pos{}
	updated := true
	for updated {
		updated = false
		for _, l := range locs {
			if l.Eval(ps) {
				updated = true
			}
		}
	}
	return locs, ps
}

func atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}
