package part02

import (
	"fmt"
	"testing"
)

func TestSolve(t *testing.T) {
	var tests = []struct {
		program string
		want    int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, test := range tests {
		testname := fmt.Sprintf("%s,%d", test.program, test.want)
		t.Run(testname, func(t *testing.T) {
			got := Solve([]rune(test.program))
			want := test.want

			if got != want {
				t.Errorf("got %d, want %d", got, want)
			}
		})
	}
}
