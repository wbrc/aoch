package aoch

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestValues(t *testing.T) {
	in := []int{1, 2, 3}
	out := slices.Collect(Values(slices.All(in)))
	if !slices.Equal(out, in) {
		t.Errorf("Values failed: %v", out)
	}
}

func TestFilter(t *testing.T) {
	t.Run("Strings", func(t *testing.T) {
		lower := func(s string) bool { r, _ := utf8.DecodeRuneInString(s); return unicode.IsLower(r) }
		result := slices.Collect(Filter(slices.Values([]string{"a", "A", "B", "c", "D"}), lower))
		if !slices.Equal(result, []string{"a", "c"}) {
			t.Errorf("Filter failed: %v", result)
		}
	})

	t.Run("Empty", func(t *testing.T) {
		result := slices.Collect(Filter(slices.Values([]int{}), func(int) bool { return true }))
		if len(result) != 0 {
			t.Errorf("Filter failed: %v", result)
		}
	})
}

func TestFilter2(t *testing.T) {
	lower := func(s string) bool { r, _ := utf8.DecodeRuneInString(s); return unicode.IsLower(r) }
	even := func(n int) bool { return n%2 == 0 }
	lowerOrEven := func(k string, v int) bool { return lower(k) || even(v) }
	in := map[string]int{"a": 1, "b": 2, "c": 3, "A": 4, "B": 5, "C": 6}
	out := maps.Collect(Filter2(maps.All(in), lowerOrEven))
	if !maps.Equal(out, map[string]int{"a": 1, "b": 2, "c": 3, "A": 4, "C": 6}) {
		t.Errorf("Filter2 failed: %v", out)
	}
}

func TestMap(t *testing.T) {
	double := func(n int) int { return n * 2 }
	in := []int{1, 2, 3}
	out := slices.Collect(Map(slices.Values(in), double))
	if !slices.Equal(out, []int{2, 4, 6}) {
		t.Errorf("Map failed: %v", out)
	}
}

func TestMap2(t *testing.T) {
	f := func(k string, v int) (string, int) { return strings.ToLower(k), v % 4 }
	in := map[string]int{"A": 1, "b": 2, "C": 3, "d": 4, "E": 5}
	out := maps.Collect(Map2(maps.All(in), f))
	if !maps.Equal(out, map[string]int{"a": 1, "b": 2, "c": 3, "d": 0, "e": 1}) {
		t.Errorf("Map2 failed: %v", out)
	}
}

func TestReduce(t *testing.T) {
	sum := func(acc, n int) int { return acc + n }
	in := []int{1, 2, 3}
	out := Reduce(slices.Values(in), sum, 0)
	if out != 6 {
		t.Errorf("Reduce failed: %v", out)
	}
}

func TestReduce2(t *testing.T) {
	f := func(acc, k, v int) int {
		return acc + k*v
	}
	in := map[int]int{1: 2, 3: 4, 5: 6}
	out := Reduce2(maps.All(in), f, 0)
	if out != 44 {
		t.Errorf("Reduce2 failed: %v", out)
	}
}

func TestGroup(t *testing.T) {
	in := []int{1, 2, 3, 0, 4, 5, 0, 6, 0, 0, 7, 0, 0, 0, 8, 0, 8}
	out := slices.Collect(Group(slices.Values(in), 0))

	if len(out) != 6 {
		t.Fatalf("Group failed: %v", out)
	}

	if !slices.Equal(slices.Collect(out[0]), []int{1, 2, 3}) {
		t.Errorf("Group failed: %v", out)
	}

	if !slices.Equal(slices.Collect(out[1]), []int{4, 5}) {
		t.Errorf("Group failed: %v", out)
	}

	if !slices.Equal(slices.Collect(out[2]), []int{6}) {
		t.Errorf("Group failed: %v", out)
	}

	if !slices.Equal(slices.Collect(out[3]), []int{7}) {
		t.Errorf("Group failed: %v", out)
	}

	if !slices.Equal(slices.Collect(out[4]), []int{8}) {
		t.Errorf("Group failed: %v", out)
	}

	if !slices.Equal(slices.Collect(out[5]), []int{8}) {
		t.Errorf("Group failed: %v", out)
	}
}
