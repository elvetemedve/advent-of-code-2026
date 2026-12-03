package main

import (
	"testing"
)

func TestSolveWithoutRotation(t *testing.T) {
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
			got := Solve(tt.input, WITHOUT_ROTATION)

			if got != tt.expected {
				t.Errorf("Solve(%s, WITHOUT_ROTATION) = %d, expected %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestSolveWithRotation(t *testing.T) {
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
			".#...",
			"....#",
			".....",
			"#....",
			"...#.",
		), expected: 1},
		{name: "map has one square", input: parseForest(
			"..#..",
			".....",
			"#...#",
			".....",
			"..#..",
		), expected: 1},
		{name: "map has six squares (4 small, 1 medium, 1 large)", input: parseForest(
			"#..#..#",
			".......",
			".......",
			"#..#..#",
			".......",
			".......",
			"#..#..#",
		), expected: 6},
		{name: "map has six squares (4 small, 1 medium, 1 large)", input: parseForest(
			"..#....",
			"....#..",
			".#....#",
			"...#...",
			"#....#.",
			"..#....",
			"....#..",
		), expected: 6},
		{name: "full 7x7 tree map", input: parseForest(
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
		), expected: 196},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Solve(tt.input, WITH_ROTATION)

			if got != tt.expected {
				t.Errorf("Solve(%s, WITH_ROTATION) = %d, expected %d", tt.input, got, tt.expected)
			}
		})
	}
}
