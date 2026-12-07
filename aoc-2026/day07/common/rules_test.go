package common

import (
	"fmt"
	"strings"
	"testing"
)

func TestSolve(t *testing.T) {
	input := `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`
	m := ParseLocations(strings.Split(input, "\n"))

	x, y := m["SHOVEL"].GetLocation(m)
	got := fmt.Sprintf("%d,%d", x, y)
	want := "10185,13797"

	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
