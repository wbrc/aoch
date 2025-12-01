package aoch

import (
	"slices"
	"strings"
	"testing"
)

func TestLines2(t *testing.T) {
	type ta struct {
		name string
		in   string
		want []string
	}

	tests := []ta{
		{"Normal", "a\nb\nc\n", []string{"a", "b", "c"}},
		{"MultipleEmpty", "a\n\n\nc\n", []string{"a", "", "", "c"}},
		{"NoNewlineEnd", "a\nc", []string{"a", "c"}},
		{"EmptyEnd", "a\n\n", []string{"a", ""}},
		{"EmptyStart", "\nd", []string{"", "d"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := slices.Collect(Lines(strings.NewReader(tt.in)))
			if !slices.Equal(out, tt.want) {
				t.Errorf("got %v, want %v", out, tt.want)
			}
		})
	}

}
