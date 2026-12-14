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
	t := slices.Clone(s)
	slices.SortFunc(t, func(a, b Position) int {
		return cmp.Or(cmp.Compare(a.j, b.j), cmp.Compare(a.i, b.i))
	})
	slices.Compact(t)
	return &PositionSet{s: t}
}

func (s PositionSet) Dist(t PositionSet) int {
	var result int
	for i := range s.s {
		result += s.s[i].Dist(t.s[i])
	}
	return result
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
	if len(x.s) != len(y.s) {
		return false
	}
	for i := range x.s {
		if x.s[i] != y.s[i] {
			return false
		}
	}
	return true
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
