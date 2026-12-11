package part02

import (
	"fmt"
	"strings"
	"testing"

	"github.com/trekawek/advent-of-code/aoc-2026/day09/part01"
)

func TestHasMultipleCircuits(t *testing.T) {
	input := `F-7#F7
L-....
F..JF.
L..7..
F.....
L-J#LJ`
	f := part01.ToField(strings.Split(input, "\n"))
	got := hasMultipleCircuits(f)
	want := false

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRepair(t *testing.T) {
	var tests = []struct {
		field string
		want  string
	}{
		{`...#..
......
F...F.
L..7..
......
...#..`, `F-7#F7
L7|FJ|
FJLJFJ
L7F7L7
FJ|L7|
L-J#LJ`},
		{`..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`, `F7F-7F7F-7
|||FJ||L7|
||||FJL-J|
|LJLJF---J
L--7#L---7
F--JF-7F7|
|F7#L7||||
|||F7|LJLJ
|||||L---7
LJLJL----J`},
	}

	for i, test := range tests {
		testname := fmt.Sprintf("test %d", i)
		t.Run(testname, func(t *testing.T) {
			input := part01.ToField(strings.Split(test.field, "\n"))
			field := input.Deduce()
			repair(field)
			got := field.String()
			want := test.want

			if got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}
