package main

import (
	"iter"
	"strconv"
	"strings"

	"github.com/wbrc/aoch"
)

var data = `4
23
1

1
9
16

2

16
33
6
`

func main() {
	lines := aoch.Parse(strings.NewReader(data))
	groups := aoch.Group(lines, "")
	prods := aoch.Map(aoch.Map(groups, func(group iter.Seq[aoch.Line]) iter.Seq[int] {
		return aoch.Map(group, func(line aoch.Line) int {
			x, _ := strconv.Atoi(string(line))
			return x
		})
	}), func(group iter.Seq[int]) int {
		prod := 1
		for x := range group {
			prod *= x
		}
		return prod
	})

	for g := range prods {
		for x := range g {
			println(x)
		}
		println()
	}

}
