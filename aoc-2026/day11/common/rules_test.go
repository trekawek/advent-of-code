package common

import (
	"fmt"
	"testing"
)

func TestBranchBoundary(t *testing.T) {
	var tests = []struct {
		ins  string
		want int
	}{
		{"acc = 10 - acc if acc < 4", 7},
		{"acc = 10 - acc if acc > 4", 6},
		{"acc = acc + 4 if acc < 10", 13},
		{"acc = acc + 4 if acc > 10", 15},
	}
	for i, test := range tests {
		testname := fmt.Sprintf("test [%d]", i)
		t.Run(testname, func(t *testing.T) {
			input := parseInstruction(test.ins)
			got := input.BranchBoundary()
			want := test.want

			if *got != want {
				t.Errorf("got %d, want %d", *got, want)
				t.Errorf("Ins = %s\n", test.ins)
				for j := test.want - 5; j < want+5; j++ {
					t.Errorf("\tins(%d)=%d\n", j, input.EvalReverse(j))
				}
			}
		})
	}
}
