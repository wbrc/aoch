package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/wbrc/aoch"
)

func run1(rdr io.Reader) (uint64, time.Duration) {
	start := time.Now()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	all := stats.Mallocs

	grid := aoch.Reduce(aoch.Parse(rdr), func(g [][]bool, l aoch.Line) [][]bool {
		return append(g, slices.Collect(aoch.Map(l.Runes(), func(r rune) bool { return r == '#' })))
	}, nil)

	var trees int
	var r, c int
	for r < len(grid) {
		if grid[r][c] {
			trees++
		}
		c = (c + 3) % len(grid[r])
		r++
	}

	fmt.Printf("num: %d\n", trees)
	runtime.ReadMemStats(&stats)
	return stats.Mallocs - all, time.Since(start)
}

func run2(rdr io.Reader) (uint64, time.Duration) {
	start := time.Now()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	all := stats.Mallocs

	var grid [][]byte
	for s := bufio.NewScanner(rdr); s.Scan(); {
		grid = append(grid, []byte(strings.TrimSpace(s.Text())))
	}
	var trees, r, c int
	for r < len(grid) {
		if grid[r][c%len(grid[r])] == '#' {
			trees++
		}
		c += 3
		r++
	}

	fmt.Printf("num: %d\n", trees)
	runtime.ReadMemStats(&stats)
	return stats.Mallocs - all, time.Since(start)
}

func main() {

	raw, _ := io.ReadAll(os.Stdin)

	var m1, m2 uint64
	var d1, d2 time.Duration

	for i := 0; i < 10; i++ {
		allocs, dur := run1(bytes.NewReader(raw))
		m1 += allocs
		d1 += dur

		allocs, dur = run2(bytes.NewReader(raw))
		m2 += allocs
		d2 += dur
	}

	fmt.Printf("1: %d %v\n", m1/10, d1/10)
	fmt.Printf("2: %d %v\n", m2/10, d2/10)

}
