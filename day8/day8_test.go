package main

import (
	"testing"
)

func TestGeneratePassword(t *testing.T) {
	tests := []struct {
		name     string
		config   passwordGeneratorConfig
		expected string
	}{
		{

			name: "No expansion (too short)",
			config: passwordGeneratorConfig{
				seed:   "abcde",
				start:  1,
				length: 3,
			},
			expected: "abc",
		},
		{

			name: "No expansion (same length)",
			config: passwordGeneratorConfig{
				seed:   "abcde",
				start:  1,
				length: 5,
			},
			expected: "abcde",
		},
		{

			name: "With expansion (1 step)",
			config: passwordGeneratorConfig{
				seed:   "abcde",
				start:  4,
				length: 3,
			},
			expected: "dea",
		},
		{

			name: "With expansion (2 steps)",
			config: passwordGeneratorConfig{
				seed:   "abcde",
				start:  4,
				length: 5,
			},
			expected: "deacb",
		},
		{

			name: "With expansion (3 steps)",
			config: passwordGeneratorConfig{
				seed:   "abcde",
				start:  1,
				length: 10,
			},
			expected: "abcdeacbed",
		},
		{

			name: "With expansion (11 steps)",
			config: passwordGeneratorConfig{
				seed:   "abcde",
				start:  60,
				length: 8,
			},
			expected: "dceacbed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Solve(tt.config)

			if got != tt.expected {
				t.Errorf("Solve(%v) =\ngot      %v\nexpected %v", tt.config, got, tt.expected)
			}
		})
	}
}

func TestCalculateStepsCount(t *testing.T) {
	tests := []struct {
		name     string
		config   passwordGeneratorConfig
		expected int
	}{
		{

			name: "No expansion (too short)",
			config: passwordGeneratorConfig{
				seed:   "abcde",
				start:  1,
				length: 3,
			},
			expected: 0,
		},
		{

			name: "With expansion (1 step)",
			config: passwordGeneratorConfig{
				seed:   "abcde",
				start:  4,
				length: 3,
			},
			expected: 1,
		},
		{
			name: "With expansion (11 steps)",
			config: passwordGeneratorConfig{
				seed:   "abcde",
				start:  60,
				length: 8,
			},
			expected: 11,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateStepsCount(tt.config)

			if got != tt.expected {
				t.Errorf("calculateStepsCount(%v) = got %d, expected %d", tt.config, got, tt.expected)
			}
		})
	}
}

func TestLongGeneratePassword(t *testing.T) {
	tests := []struct {
		name     string
		config   passwordGeneratorConfig
		expected string
	}{
		{
			name: "With expansion (11 steps)",
			config: passwordGeneratorConfig{
				seed:   "abcde",
				start:  60,
				length: 8,
			},
			expected: "edebcaac",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Solve2(tt.config)

			if got != tt.expected {
				t.Errorf("Solve(%v) =\ngot      %v\nexpected %v", tt.config, got, tt.expected)
			}
		})
	}
}
