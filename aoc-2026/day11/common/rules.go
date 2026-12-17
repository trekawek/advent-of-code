package common

import (
	"cmp"
	"regexp"
	"strconv"
	"strings"
)

var instructionPattern = regexp.MustCompile(`acc = ([\w\-]+) ([+\-]) ([\w\-]+)( if acc ([<>]) ([\-\d]+))?`)

type Range struct {
	from *int
	to   *int
}

func NewRange(from, to *int) *Range {
	return &Range{from, to}
}

func equals(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func Equals(a, b Range) bool {
	return equals(a.from, b.from) && equals(a.to, b.to)
}

func compare(a, b *int) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}
	return cmp.Compare(*a, *b)
}

func Compare(a, b Range) int {
	return cmp.Or(compare(a.from, b.from), compare(a.to, b.to))
}

func (r Range) String() string {
	b := strings.Builder{}
	b.WriteString("[")
	if r.from == nil {
		b.WriteString("-inf")
	} else {
		b.WriteString(strconv.Itoa(*r.from))
	}
	b.WriteString(",")
	if r.to == nil {
		b.WriteString("+inf")
	} else {
		b.WriteString(strconv.Itoa(*r.to))
	}
	b.WriteString("]")
	return b.String()
}

func (r Range) Includes(b int) bool {
	if r.from != nil && b < *r.from {
		return false
	}
	if r.to != nil && b > *r.to {
		return false
	}
	return true
}

func (r Range) Split(b int) []Range {
	if !r.Includes(b) {
		return []Range{r}
	}
	if r.to != nil && *r.to == b {
		return []Range{r}
	}
	b1 := b + 1
	return []Range{
		{r.from, &b},
		{&b1, r.to},
	}
}

type accPlusX struct {
	x int
}

func (o accPlusX) Eval(acc int) int {
	return acc + o.x
}

func (o accPlusX) EvalRange(r Range) Range {
	result := Range{}

	if r.from != nil {
		newFrom := *r.from + o.x
		result.from = &newFrom
	}

	if r.to != nil {
		newTo := *r.to + o.x
		result.to = &newTo
	}

	return result
}

type xMinusAcc struct {
	x int
}

func (o xMinusAcc) Eval(acc int) int {
	return o.x - acc
}

func (o xMinusAcc) EvalRange(r Range) Range {
	result := Range{}

	if r.from != nil {
		newTo := o.x - *r.from
		result.to = &newTo
	}

	if r.to != nil {
		newFrom := o.x - *r.to
		result.from = &newFrom
	}

	return result
}

type accComp struct {
	operator rune
	value    int
}

func (o accComp) eval(acc int) bool {
	switch o.operator {
	case '>':
		return acc > o.value
	case '<':
		return acc < o.value
	default:
		panic("invalid operator: " + string(o.operator))
	}
}

type operation interface {
	Eval(acc int) int
	EvalRange(r Range) Range
}

type Ins struct {
	op  operation
	con *accComp
}

func (i *Ins) Eval(acc int) int {
	if i.con == nil || i.con.eval(acc) {
		return i.op.Eval(acc)
	}
	return acc
}

func (i *Ins) EvalRange(r Range) []Range {
	if i.con == nil {
		return []Range{i.op.EvalRange(r)}
	}
	if i.con.operator == '<' {
		if r.to != nil && *r.to < i.con.value {
			return []Range{i.op.EvalRange(r)}
		}
		b := i.con.value - 1
		ranges := r.Split(b)
		if len(ranges) == 2 {
			return []Range{i.op.EvalRange(ranges[0]), ranges[1]}
		}
	} else if i.con.operator == '>' {
		if r.from != nil && *r.from > i.con.value {
			return []Range{i.op.EvalRange(r)}
		}
		b := i.con.value
		ranges := r.Split(b)
		if len(ranges) == 2 {
			return []Range{ranges[0], i.op.EvalRange(ranges[1])}
		}
	}
	return []Range{r}
}

func parseInstruction(s string) Ins {
	g := instructionPattern.FindStringSubmatch(s)
	if g == nil {
		panic("invalid instruction: " + s)
	}
	a1 := g[1]
	op := g[2]
	a2 := g[3]

	i := Ins{}
	if a1 == "acc" && op == "+" {
		i.op = accPlusX{x: atoi(a2)}
	} else if a2 == "acc" && op == "-" {
		i.op = xMinusAcc{x: atoi(a1)}
	}

	if g[5] != "" {
		condOp := g[5]
		condVal := g[6]

		i.con = &accComp{operator: rune(condOp[0]), value: atoi(condVal)}
	}

	return i
}

func ParseInstructions(lines []string) []Ins {
	var s []Ins
	for _, l := range lines {
		i := parseInstruction(l)
		s = append(s, i)
	}
	return s
}

func Solve(lines []string, acc int) int {
	for _, i := range ParseInstructions(lines) {
		acc = i.Eval(acc)
	}
	return acc
}

func atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}
