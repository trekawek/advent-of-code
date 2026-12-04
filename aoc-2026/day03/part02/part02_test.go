package part02

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestSolve(t *testing.T) {
	var tests = []struct {
		field string
		want  int
	}{
		{`
#...#
.....
.....
.....
#...#
`, 1},
		{`
.#...
....#
.....
#....
...#.
`, 1},
		{`
..#..
.....
#...#
.....
..#..
`, 1},
		{`
....#..
.......
#......
.......
......#
.......
..#....
`, 1},
		{`
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
`, 6},
		{`
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`, 6},
		{`
#.###
.##.#
##.##
.#.#.
.##.#
`, 5},
		{`
#######
#######
#######
#######
#######
#######
#######
`, 196},
	}

	for i, test := range tests {
		testname := fmt.Sprintf("test %d", i)
		t.Run(testname, func(t *testing.T) {
			field := strings.Split(test.field, "\n")
			field = slices.DeleteFunc(field, func(s string) bool { return len(s) == 0 })
			got := Solve(field)
			want := test.want

			if got != want {
				t.Errorf("got %d, want %d", got, want)
			}
		})
	}
}
