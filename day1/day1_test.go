package main

import (
	"testing"
)

func TestSolve(t *testing.T) {
	tests := []struct {
		name      string
		input     []int
		expected  int
		direction Direction
	}{
		{name: "empty list", input: nil, expected: 0, direction: MOST_COMMON},
		{name: "single id", input: []int{5}, expected: 5, direction: MOST_COMMON},
		{name: "duplicated id", input: []int{5, 5}, expected: 5, direction: MOST_COMMON},
		{name: "three unique ids", input: []int{2, 3, 5}, expected: 30, direction: MOST_COMMON},
		{name: "more than three ids with duplications", input: []int{1, 2, 2, 3, 3, 3, 5, 7, 7, 7}, expected: 42, direction: MOST_COMMON},
		{name: "more than three ids with duplications", input: []int{1, 2, 2, 3, 3, 3, 5, 7, 7, 7}, expected: 10, direction: LEAST_COMMON},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Solve(tt.input, tt.direction)

			if got != tt.expected {
				t.Errorf("Solve(%v, %s) = %d, expected %d", tt.input, tt.direction, got, tt.expected)
			}
		})
	}
}
