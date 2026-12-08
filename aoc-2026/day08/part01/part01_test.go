package part01

import (
	"strings"
	"testing"
)

func TestSolve(t *testing.T) {
	input := `Seed: abcde
Password start: 60
Password length: 8`
	got := Solve(strings.Split(input, "\n"))
	want := "dceacbed"

	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
