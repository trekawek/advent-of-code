package part02

import (
	"testing"
)

func TestGetC(t *testing.T) {
	for i, want := range []rune("abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc") {
		got, _ := getC("abcde", i)
		if got != want {
			t.Errorf("got %c, want %c at %d", got, want, i)
		}
	}

}
