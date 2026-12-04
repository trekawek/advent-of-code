package part01

import (
	"fmt"
	"testing"
)

func TestProgramLength(t *testing.T) {
	var tests = []struct {
		barcode string
		want    int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}

	for _, test := range tests {
		testname := fmt.Sprintf("%s,%d", test.barcode, test.want)
		t.Run(testname, func(t *testing.T) {
			got := programLength(test.barcode)
			want := test.want

			if got != want {
				t.Errorf("got %d, want %d", got, want)
			}
		})
	}
}

func TestMatches(t *testing.T) {
	var tests = []struct {
		barcode string
		program string
		want    int
	}{
		{"rgbrgbrgbr", "r", 1},
		{"rgbrgbrgbr", "rgb", 10},
		{"?rv", "vr", 3},
		{"?rv", "rv", -1},
		{"o??v???y", "ovyvo", 8},
	}

	for _, test := range tests {
		testname := fmt.Sprintf("%s,%s", test.barcode, test.program)
		t.Run(testname, func(t *testing.T) {
			got := matches(test.barcode, []rune(test.program))
			want := test.want

			if got != want {
				t.Errorf("got %d, want %d", got, want)
			}
		})
	}
}
