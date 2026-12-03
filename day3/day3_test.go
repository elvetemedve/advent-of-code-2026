package main

import (
	"testing"
)

func TestSolve(t *testing.T) {
	tests := []struct {
		name     string
		input    Forest
		expected int
	}{
		{name: "map has one square", input: parseForest(
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		), expected: 1},
		{name: "map has one square", input: parseForest(
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		), expected: 1},
		{name: "map has one square", input: parseForest(
			".....",
			".....",
			".##..",
			".##..",
			".....",
		), expected: 1},
		{name: "map has one square", input: parseForest(
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		), expected: 1},
		{name: "map has two squares", input: parseForest(
			"#...#",
			".##..",
			".##..",
			".....",
			"#...#",
		), expected: 2},
		{name: "map has two squares", input: parseForest(
			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		), expected: 2},
		{name: "map has five squares", input: parseForest(
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		), expected: 5},
		{name: "map has thirty squares", input: parseForest(
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		), expected: 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Solve(tt.input)

			if got != tt.expected {
				t.Errorf("Solve(%s) = %d, expected %d", tt.input, got, tt.expected)
			}
		})
	}
}
