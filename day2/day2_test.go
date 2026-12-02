package main

import (
	"testing"
)

func TestSolve(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{name: "robot moves 1 step", input: "o", expected: 1},
		{name: "robot moves 3 steps", input: "g", expected: 3},
		{name: "robot moves from red to red", input: "r", expected: 6},
		{name: "robot program has multiple moves", input: "roygbv", expected: 11},
		{name: "robot program has multiple moves", input: "vbgyor", expected: 30},
		{name: "robot program has multiple moves", input: "vvvvvv", expected: 35},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Solve(tt.input)

			if got != tt.expected {
				t.Errorf("Solve(%q) = %d, expected %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestTransform(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "longest distance re-order", input: "rybryb", expected: "rrbbyy"},
		{name: "longest distance re-order", input: "vrvbvg", expected: "rvvvbg"},
		{name: "longest distance re-order", input: "groovyyoyo", expected: "rvgyyyoooo"},
		{name: "longest distance re-order", input: "roygbvroygbvroygbv", expected: "rrrvvvbbbgggyyyooo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Transform(tt.input)

			if got != tt.expected {
				t.Errorf("Transform(%q) = %s, expected %s", tt.input, got, tt.expected)
			}
		})
	}
}
