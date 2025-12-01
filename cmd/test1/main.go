package main

import (
	"fmt"
	"os"

	"github.com/wbrc/aoch"
)

func main() {
	lines := aoch.Parse(os.Stdin)
	valid := aoch.Filter(lines, func(f aoch.Line) bool {
		var min, max int
		var letter rune
		var password string

		f.Scanf("%d-%d %c: %s", &min, &max, &letter, &password)

		var count int
		for i, r := range password {
			if r == letter && (i+1 == min || i+1 == max) {
				count++
			}
		}

		return count == 1
	})
	fmt.Println(aoch.Count(valid))
}
