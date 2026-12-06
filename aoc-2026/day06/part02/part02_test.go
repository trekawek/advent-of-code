package part02

import (
	"strings"
	"testing"
)

func TestSolve(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
	got := Solve(strings.Split(input, "\n"), 6, []Coords{
		NewCords(4, -5, -5),
		NewCords(9, -4, -5),
	})
	want := "-4,-4"

	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
