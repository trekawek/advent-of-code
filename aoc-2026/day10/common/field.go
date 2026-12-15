package common

import (
	"slices"
	"strings"
)

type Field[T comparable] [][]T

func NewField[T comparable](height, width int, e T) Field[T] {
	var field [][]T
	for range height {
		field = append(field, slices.Repeat([]T{e}, width))
	}
	return field
}

func ToField(lines []string) Field[rune] {
	var field [][]rune
	for _, l := range lines {
		if len(l) == 0 {
			continue
		}
		field = append(field, []rune(l))
	}
	return field
}

func (f Field[T]) Get(p Position) T {
	return f[p.i][p.j]
}

func (f Field[T]) Set(p Position, e T) {
	f[p.i][p.j] = e
}

func (f Field[T]) Height() int {
	return len(f)
}

func (f Field[T]) Width() int {
	if f.Height() > 0 {
		return len(f[0])
	}
	return 0
}

func String(f Field[rune]) string {
	b := strings.Builder{}
	for i, r := range f {
		b.WriteString(string(r))
		if i < len(f)-1 {
			b.WriteRune('\n')
		}
	}
	return b.String()
}
