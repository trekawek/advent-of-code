package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var appendPattern = regexp.MustCompile(`\[(\d+)\]`)

var multiplyPattern = regexp.MustCompile(`\[\*(\d+)\]`)

var dividePattern = regexp.MustCompile(`\[\/(\d+)\]`)

var replacePattern = regexp.MustCompile(`\[(\d+)->(\d+)\]`)

var octPattern = regexp.MustCompile(`\[oct\]`)

var bkspPattern = regexp.MustCompile(`\[bksp\]`)

type appendCmd struct {
	a int
}

type multiplyCmd struct {
	a int
}

type divideCmd struct {
	a int
}

type replaceCmd struct {
	a, b int
}

type octCmd struct{}

type bkspCmd struct{}

type Cmd interface {
	Apply(s int) int
	String() string
}

func (c *appendCmd) Apply(i int) int {
	if i == 0 {
		return c.a
	}
	return atoi(itoa(i) + itoa(c.a))
}

func (c *appendCmd) String() string {
	return fmt.Sprintf("[%d]", c.a)
}

func (c *multiplyCmd) Apply(i int) int {
	return i * c.a
}

func (c *multiplyCmd) String() string {
	return fmt.Sprintf("[*%d]", c.a)
}

func (c *divideCmd) Apply(i int) int {
	return i / c.a
}

func (c *divideCmd) String() string {
	return fmt.Sprintf("[/%d]", c.a)
}
func (c *replaceCmd) Apply(s int) int {
	return atoi(strings.ReplaceAll(itoa(s), itoa(c.a), itoa(c.b)))
}

func (c *replaceCmd) String() string {
	return fmt.Sprintf("[%d->%d]", c.a, c.b)
}
func (c *octCmd) Apply(i int) int {
	return int(atoi(strconv.FormatInt(int64(i), 8)))
}

func (c *octCmd) String() string {
	return "[oct]"
}

func (c *bkspCmd) Apply(i int) int {
	s := itoa(i)
	if len(s) == 1 {
		return 0
	}
	return atoi(s[0 : len(s)-1])
}

func (c *bkspCmd) String() string {
	return "[bksp]"
}

func ParseCmd(s string) Cmd {
	if g := appendPattern.FindStringSubmatch(s); g != nil {
		a := atoi(g[1])
		return &appendCmd{a}
	}
	if g := multiplyPattern.FindStringSubmatch(s); g != nil {
		a := atoi(g[1])
		return &multiplyCmd{a}
	}
	if g := dividePattern.FindStringSubmatch(s); g != nil {
		a := atoi(g[1])
		return &divideCmd{a}
	}
	if g := replacePattern.FindStringSubmatch(s); g != nil {
		a := atoi(g[1])
		b := atoi(g[2])
		return &replaceCmd{a, b}
	}
	if octPattern.FindString(s) != "" {
		return &octCmd{}
	}
	if bkspPattern.FindString(s) != "" {
		return &bkspCmd{}
	}
	panic("Invalid cmd: " + s)
}

func atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}

func itoa(i int) string {
	return strconv.Itoa(i)
}
