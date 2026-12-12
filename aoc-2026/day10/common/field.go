package common

import (
	"strings"
)

type Field [][]rune

func ToField(lines []string) Field {
	var field [][]rune
	for _, l := range lines {
		field = append(field, []rune(l))
	}
	return field
}

func (f Field) Get(p Position) rune {
	return f[p.i][p.j]
}

func (f Field) Set(p Position, r rune) {
	f[p.i][p.j] = r
}

func (f Field) String() string {
	b := strings.Builder{}
	for i, r := range f {
		b.WriteString(string(r))
		if i < len(f)-1 {
			b.WriteRune('\n')
		}
	}
	return b.String()
}
