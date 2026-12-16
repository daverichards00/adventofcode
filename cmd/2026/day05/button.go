package main

import (
	"strconv"
	"strings"

	"github.com/daverichards00/adventofcode/internal/convert"
)

type button interface {
	press(int) int
}

func newButton(s string) button {
	s = strings.Trim(s, "[]")
	if s == "oct" {
		return oct{}
	}
	if s == "bksp" {
		return bksp{}
	}
	if s[0] == '*' {
		return mul{convert.StrToInt(s[1:])}
	}
	if s[0] == '/' {
		return div{convert.StrToInt(s[1:])}
	}
	if strings.Contains(s, "->") {
		n := strings.Split(s, "->")
		if len(n) != 2 {
			panic("invalid button")
		}
		return repl{convert.StrToInt(n[0]), convert.StrToInt(n[1])}
	}
	return inp{convert.StrToInt(s)}
}

type inp struct {
	val int
}

func (b inp) press(i int) int {
	return (i * 10) + b.val
}

type mul struct {
	val int
}

func (b mul) press(i int) int {
	return i * b.val
}

type div struct {
	val int
}

func (b div) press(i int) int {
	return i / b.val
}

type repl struct {
	from, to int
}

func (b repl) press(i int) int {
	d := convert.IntToDigits(i)
	n := make([]int, len(d))
	for j := range d {
		if d[j] == b.from {
			n[j] = b.to
			continue
		}
		n[j] = d[j]
	}
	return convert.DigitsToInt(n)
}

type oct struct{}

func (b oct) press(i int) int {
	o, _ := strconv.ParseInt(strconv.FormatInt(int64(i), 8), 10, 64)
	return int(o)
}

type bksp struct{}

func (b bksp) press(i int) int {
	return i / 10
}
