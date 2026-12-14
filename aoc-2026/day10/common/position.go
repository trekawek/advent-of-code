package common

import (
	"fmt"
	"math"
)

type Position struct {
	i, j int
}

func NewPosition(i, j int) Position {
	return Position{i, j}
}

func (p Position) Plus(q Position) Position {
	return Position{
		p.i + q.i,
		p.j + q.j,
	}
}

func (p Position) Dist(q Position) int {
	return int(math.Abs(float64(p.i-q.i)) + math.Abs(float64(p.j-q.j)))
}

func (p Position) String() string {
	return fmt.Sprintf("%d,%d", p.i, p.j)
}
