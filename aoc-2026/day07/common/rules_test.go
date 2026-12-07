package common

import (
	"testing"
)

func TestEvalAbs(t *testing.T) {
	ps := map[string]Pos{}
	l := &absLoc{"X", Pos{123, 456}}

	got := l.Eval(ps)
	want := true
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	got2 := ps["X"]
	want2 := Pos{123, 456}
	if got2 != want2 {
		t.Errorf("got %v, want %v", got2, want2)
	}

	got = l.Eval(ps)
	want = false
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEvalRelY(t *testing.T) {
	ps := map[string]Pos{}
	ps["X"] = Pos{123, 456}
	l := &relLoc{"Y", "X", Pos{-2, 8}}

	got := l.Eval(ps)
	want := true
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	got2 := ps["Y"]
	want2 := Pos{121, 464}
	if got2 != want2 {
		t.Errorf("got %v, want %v", got2, want2)
	}

	got = l.Eval(ps)
	want = false
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEvalRelX(t *testing.T) {
	ps := map[string]Pos{}
	ps["Y"] = Pos{121, 464}
	l := &relLoc{"Y", "X", Pos{-2, 8}}

	got := l.Eval(ps)
	want := true
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	got2 := ps["X"]
	want2 := Pos{123, 456}
	if got2 != want2 {
		t.Errorf("got %v, want %v", got2, want2)
	}

	got = l.Eval(ps)
	want = false
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEvalMidZ(t *testing.T) {
	ps := map[string]Pos{}
	ps["X"] = Pos{123, 456}
	ps["Y"] = Pos{121, 464}
	l := &midLoc{"Z", "X", "Y"}

	got := l.Eval(ps)
	want := true
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	got2 := ps["Z"]
	want2 := Pos{122, 460}
	if got2 != want2 {
		t.Errorf("got %v, want %v", got2, want2)
	}

	got = l.Eval(ps)
	want = false
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEvalMidX(t *testing.T) {
	ps := map[string]Pos{}
	ps["Y"] = Pos{121, 464}
	ps["Z"] = Pos{122, 460}
	l := &midLoc{"Z", "X", "Y"}

	got := l.Eval(ps)
	want := true
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	got2 := ps["X"]
	want2 := Pos{123, 456}
	if got2 != want2 {
		t.Errorf("got %v, want %v", got2, want2)
	}

	got = l.Eval(ps)
	want = false
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEvalMidY(t *testing.T) {
	ps := map[string]Pos{}
	ps["X"] = Pos{123, 456}
	ps["Z"] = Pos{122, 460}
	l := &midLoc{"Z", "X", "Y"}

	got := l.Eval(ps)
	want := true
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	got2 := ps["Y"]
	want2 := Pos{121, 464}
	if got2 != want2 {
		t.Errorf("got %v, want %v", got2, want2)
	}

	got = l.Eval(ps)
	want = false
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
