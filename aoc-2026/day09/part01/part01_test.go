package part01

import (
	"fmt"
	"strings"
	"testing"
)

func TestDeduce(t *testing.T) {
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
L.....
F..JF.
L..7..
F.....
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
..........`, `F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J`},
	}

	for i, test := range tests {
		testname := fmt.Sprintf("test %d", i)
		t.Run(testname, func(t *testing.T) {
			input := ToField(strings.Split(test.field, "\n"))
			got := input.Deduce().String()
			want := test.want

			if got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

func TestCost(t *testing.T) {
	var tests = []struct {
		field string
		want  int
	}{
		{`F-7#F7
L.....
F..JF.
L..7..
F.....
L-J#LJ`, 290521},
		{`F-7
|#|
L-J`, 50104}, {`F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J`, 1853455},
	}

	for i, test := range tests {
		testname := fmt.Sprintf("test %d", i)
		t.Run(testname, func(t *testing.T) {
			input := ToField(strings.Split(test.field, "\n"))
			got := input.Cost()
			want := test.want

			if got != want {
				t.Errorf("got %d, want %d", got, want)
			}
		})
	}
}
