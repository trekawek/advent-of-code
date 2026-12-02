package part01

import (
	"fmt"
	"testing"
)

func TestSolve(t *testing.T) {
	var tests = []struct {
		program string
		want    int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, test := range tests {
		testname := fmt.Sprintf("%s,%d", test.program, test.want)
		t.Run(testname, func(t *testing.T) {
			got := Solve(test.program)
			want := test.want

			if got != want {
				t.Errorf("got %d, want %d", got, want)
			}
		})
	}
}
