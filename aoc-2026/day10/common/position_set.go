package common

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type PositionSet struct {
	s []Position
}

func NewSet(s []Position) *PositionSet {
	set := slices.Clone(s)
	slices.SortFunc(set, func(a, b Position) int {
		return cmp.Or(cmp.Compare(a.j, b.j), cmp.Compare(a.i, b.i))
	})
	slices.Compact(set)
	return &PositionSet{s: set}
}

func SetFromString(s string) *PositionSet {
	var ps []Position
	for _, p := range strings.Split(s, ";") {
		var i, j int
		fmt.Sscanf(p, "[%d,%d]", &i, &j)
		ps = append(ps, NewPosition(i, j))
	}
	return NewSet(ps)
}

func Equal(x, y PositionSet) bool {
	s1 := x.UniqueSlice()
	s2 := y.UniqueSlice()

	if len(s1) != len(s2) {
		return false
	}
	for i := range s1 {
		if s1[i] != s2[i] {
			return false
		}
	}
	return true
}

func (s *PositionSet) UniqueSlice() []Position {
	set := slices.Clone(s.s)
	slices.SortFunc(set, func(a, b Position) int {
		return cmp.Or(cmp.Compare(a.j, b.j), cmp.Compare(a.i, b.i))
	})
	slices.Compact(set)
	return set
}

func (s *PositionSet) String() string {
	b := &strings.Builder{}
	for i, p := range s.s {
		fmt.Fprintf(b, "[%s]", p.String())
		if i < len(s.s)-1 {
			b.WriteRune(';')
		}
	}
	return b.String()
}

func (s *PositionSet) Slice() []Position {
	return s.s
}
