package part01

import (
	"strings"
)

type Field [][]rune

// # 35
// . 46
var costs = map[rune]int{
	'|': 2,  // 124
	'-': 3,  // 45
	'F': 5,  // 70
	'7': 7,  // 55
	'L': 11, // 76
	'J': 13, // 74
}

type Direction int

const (
	DirUp Direction = iota
	DirLeft
	DirRight
	DirDown
)

func IsOpen(r rune, d Direction) bool {
	switch d {
	case DirUp:
		return r == 'L' || r == 'J' || r == '|'
	case DirLeft:
		return r == '7' || r == 'J' || r == '-'
	case DirRight:
		return r == 'L' || r == 'F' || r == '-'
	case DirDown:
		return r == 'F' || r == '7' || r == '|'
	}
	return false
}

func IsClosed(r rune, d Direction) bool {
	return r != '.' && !IsOpen(r, d)
}

func ToField(lines []string) Field {
	var field [][]rune
	for _, l := range lines {
		field = append(field, []rune(l))
	}
	return field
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

func (f Field) Get(i, j int) rune {
	if i < 0 || i >= len(f) {
		return '#'
	}
	if j < 0 || j >= len(f[0]) {
		return '#'
	}
	return f[i][j]
}

func (f Field) Deduce() Field {
	updated := true
	for updated {
		updated = false
		for i := range len(f) {
			for j := range len(f[0]) {
				p := f[i][j]
				if p != '.' {
					continue
				}
				q := p
				s := []rune{
					DirUp:    f.Get(i-1, j),
					DirLeft:  f.Get(i, j-1),
					DirRight: f.Get(i, j+1),
					DirDown:  f.Get(i+1, j),
				}
				if IsOpen(s[DirUp], DirDown) {
					if IsOpen(s[DirLeft], DirRight) {
						q = 'J'
					}
					if IsOpen(s[DirDown], DirUp) {
						q = '|'
					}
					if IsOpen(s[DirRight], DirLeft) {
						q = 'L'
					}
				} else if IsClosed(s[DirUp], DirDown) {
					if IsClosed(s[DirLeft], DirRight) {
						q = 'F'
					}
					if IsClosed(s[DirDown], DirUp) {
						q = '-'
					}
					if IsClosed(s[DirRight], DirLeft) {
						q = '7'
					}
				}
				if IsOpen(s[DirLeft], DirRight) {
					if IsOpen(s[DirRight], DirLeft) {
						q = '-'
					}
				} else if IsClosed(s[DirLeft], DirRight) {
					if IsClosed(s[DirRight], DirLeft) {
						q = '|'
					}
				}
				if IsOpen(s[DirDown], DirUp) {
					if IsOpen(s[DirLeft], DirRight) {
						q = '7'
					}
					if IsOpen(s[DirRight], DirLeft) {
						q = 'F'
					}
				} else if IsClosed(s[DirDown], DirUp) {
					if IsClosed(s[DirLeft], DirRight) {
						q = 'L'
					}
					if IsClosed(s[DirRight], DirLeft) {
						q = 'J'
					}
				}
				if p != q {
					f[i][j] = q
					updated = true
				}
			}
		}
	}
	return f
}

func (f Field) Cost() int {
	var total int
	for i, r := range f {
		for j, t := range r {
			c := costs[t] * (1 + i + j*1000)
			total += c
		}
	}
	return total
}

func Solve(lines []string) int {
	return ToField(lines).Deduce().Cost()
}
