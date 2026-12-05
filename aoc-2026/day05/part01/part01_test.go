package part01

import (
	"testing"
)

func TestSolve(t *testing.T) {
	got := Solve("[9] [*9] [/2] [1->9] [oct] [bksp]")
	want := 4268

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
