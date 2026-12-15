package common

import (
	"regexp"
	"strconv"
)

var instructionPattern = regexp.MustCompile(`acc = ([\w\-]+) ([+\-]) ([\w\-]+)( if acc ([<>]) ([\-\d]+))?`)

type accPlusX struct {
	x int
}

func (o accPlusX) Eval(acc int) int {
	return acc + o.x
}

func (o accPlusX) EvalReverse(acc int) int {
	return acc - o.x
}

func (o accPlusX) IsNegative() bool {
	return false
}

type xMinusAcc struct {
	x int
}

func (o xMinusAcc) Eval(acc int) int {
	return o.x - acc
}
func (o xMinusAcc) EvalReverse(acc int) int {
	return o.x - acc
}

func (o xMinusAcc) IsNegative() bool {
	return true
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
	EvalReverse(acc int) int
	IsNegative() bool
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

func (i *Ins) BranchBoundary() *int {
	if i.con == nil {
		return nil
	}
	boundary := i.op.Eval(i.con.value)
	if i.con.operator == '<' && i.op.IsNegative() {
		boundary++
	} else if i.con.operator == '<' && !i.op.IsNegative() {
		boundary--
	} else if i.con.operator == '>' && !i.op.IsNegative() {
		boundary++
	}

	return &boundary
}

func (i *Ins) EvalReverse(acc int) []int {
	var results []int
	if i.con != nil {
		results = append(results, acc)
		acc = i.op.EvalReverse(acc)
		if i.con.eval(acc) {
			results = append(results, acc)
		}
	} else {
		results = append(results, i.op.EvalReverse(acc))
	}
	return results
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
