package aoch

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"strings"
)

// Lines returns a new iterator that yields the lines of the input reader.
func Lines(r io.Reader) iter.Seq[string] {
	return Values(Lines2(r))
}

// Lines2 returns a new iterator that yields the lines of the input reader.
func Lines2(r io.Reader) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		var n int
		s := bufio.NewScanner(r)
		for s.Scan() {
			if !yield(n, s.Text()) {
				return
			}
			n++
		}
	}
}

func Parse(r io.Reader) iter.Seq[Line] {
	return Map(Lines(r), func(l string) Line { return Line(l) })
}

type Line string

func (l Line) Runes() iter.Seq[rune] {
	return func(yield func(rune) bool) {
		for _, r := range l {
			if !yield(r) {
				return
			}
		}
	}
}

func (f Line) Fields() []string {
	return strings.Fields(string(f))
}

func (f Line) Split(sep string) []string {
	return strings.Split(string(f), sep)
}

func (f Line) Scanf(format string, args ...any) {
	_, err := fmt.Sscanf(string(f), format, args...)
	if err != nil {
		panic(err)
	}
}
