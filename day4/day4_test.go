package main

import (
	"iter"
	"slices"
	"testing"
)

func TestCalculateCost(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{name: "empty barcode", input: "", expected: 0},
		{name: "one color barcode", input: "b", expected: 1},
		{name: "fully readable barcode", input: "bbbb", expected: 1},
		{name: "fully readable barcode", input: "rgbrgbrgbr", expected: 3},
		{name: "one unreadable character in barcode (all bound to color)", input: "?rv", expected: 2},
		{name: "five unreadable characters in barcode (one bound to color)", input: "o??v???y", expected: 5},
		{name: "five unreadable characters in barcode (one bound to color)", input: "??bg?v??", expected: 4},
		{name: "seven unreadable characters in barcode (all bound to color)", input: "??b?????", expected: 1},
		{name: "all unreadable characters in barcode (no bound to color)", input: "???", expected: 1},
		{name: "two color barcode", input: "vb", expected: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateCost(tt.input)

			if got != tt.expected {
				t.Errorf("CalculateCost(%q) = %d, expected %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestSolve(t *testing.T) {
	tests := []struct {
		name     string
		input    iter.Seq[string]
		expected int
	}{
		{name: "6 barcodes", input: slices.Values([]string{
			"rgbrgbrgbr",
			"?rv",
			"o??v???y",
			"??bg?v??",
			"??b?????",
			"???",
		}), expected: 16},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Solve(tt.input)

			if got != tt.expected {
				t.Errorf("%q: Solve(...) = %d, expected %d", tt.name, got, tt.expected)
			}
		})
	}
}
