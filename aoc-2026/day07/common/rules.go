package common

import (
	"fmt"
	"log"
	"math"
	"regexp"
	"slices"
	"strconv"

	"gonum.org/v1/gonum/mat"
)

var absLocPattern = regexp.MustCompile(`([A-Z]+) is at (\d+),(\d+)`)

var relLocPattern = regexp.MustCompile(`([A-Z]+) is ([+\-0-9]+),\+?([+\-0-9]+) from ([A-Z]+)`)

var midLocPattern = regexp.MustCompile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)

type Pos struct {
	X, Y int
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

type loc interface {
	getRow() (map[string]int, Pos)
}

// X is at 123,456
// X = pos
func (l *absLoc) getRow() (map[string]int, Pos) {
	return map[string]int{
		l.x: 1,
	}, l.pos
}

// Y is -2,+8 from X
// Y = offset + X
// Y - X = offset
func (l *relLoc) getRow() (map[string]int, Pos) {
	return map[string]int{
		l.y: 1,
		l.x: -1,
	}, l.offset
}

// Z is between X and Y
// Z = (X+Y)/2
// 2*Z = X+Y
// X+Y-2*Z = 0
func (l *midLoc) getRow() (map[string]int, Pos) {
	return map[string]int{
		l.x: 1,
		l.y: 1,
		l.z: -2,
	}, Pos{0, 0}
}

func parseLocation(s string) loc {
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

func ParseLocations(lines []string) []loc {
	var locs []loc
	for _, l := range lines {
		k := parseLocation(l)
		locs = append(locs, k)
	}
	return locs
}

func Solve(locs []loc) ([]string, []Pos) {
	var labels []string
	for _, l := range locs {
		vars, _ := l.getRow()
		for v := range vars {
			labels = append(labels, v)
		}
	}
	slices.Sort(labels)
	labels = slices.Compact(labels)

	matrix := []float64{}
	vector1 := []float64{}
	vector2 := []float64{}
	for _, l := range locs {
		row := make([]float64, len(labels))
		vars, val := l.getRow()
		for n, v := range vars {
			i := slices.Index(labels, n)
			row[i] = float64(v)
		}
		matrix = append(matrix, row...)
		vector1 = append(vector1, float64(val.X))
		vector2 = append(vector2, float64(val.Y))
	}

	a := mat.NewDense(len(locs), len(labels), matrix)
	b1 := mat.NewVecDense(len(locs), vector1)
	b2 := mat.NewVecDense(len(locs), vector2)

	var x1, x2 mat.VecDense
	if err := x1.SolveVec(a, b1); err != nil {
		log.Fatalf("Failed to solve system (matrix may be singular): %v", err)
	}
	if err := x2.SolveVec(a, b2); err != nil {
		log.Fatalf("Failed to solve system (matrix may be singular): %v", err)
	}

	var results []Pos
	for i := range labels {
		results = append(results, Pos{
			int(math.Round(x1.AtVec(i))), int(math.Round(x2.AtVec(i))),
		})
	}
	return labels, results
}

func atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}
