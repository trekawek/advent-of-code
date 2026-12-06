package part01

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
	got := Solve(strings.Split(input, "\n"))
	want := 6

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
