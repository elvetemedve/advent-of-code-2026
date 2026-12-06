package main

import (
	"slices"
	"testing"
)

func TestButtonOperations(t *testing.T) {
	tests := []struct {
		name         string
		displayValue int
		button       Button
		expected     int
	}{
		{name: "Number button press on empty display", displayValue: 0, button: NumberButton{value: 9}, expected: 9},
		{name: "Number button press on non-empty display", displayValue: 99, button: NumberButton{value: 9}, expected: 999},
		{name: "Multiply button press on empty display", displayValue: 0, button: MultiplyButton{value: 9}, expected: 0},
		{name: "Multiply button press on non-empty display", displayValue: 7, button: MultiplyButton{value: 9}, expected: 63},
		{name: "Divide button press on empty display", displayValue: 0, button: DivideButton{value: 9}, expected: 0},
		{name: "Divide button press on non-empty display", displayValue: 21, button: DivideButton{value: 9}, expected: 2},
		{name: "Replace button press on empty display", displayValue: 0, button: ReplaceButton{fromValue: 0, toValue: 9}, expected: 9},
		{name: "Replace button press on non-empty display", displayValue: 101, button: ReplaceButton{fromValue: 1, toValue: 9}, expected: 909},
		{name: "Octal button press on empty display", displayValue: 0, button: OctalButton{}, expected: 0},
		{name: "Octal button press on non-empty display", displayValue: 9, button: OctalButton{}, expected: 11},
		{name: "Backspace button press on empty display", displayValue: 0, button: BackspaceButton{}, expected: 0},
		{name: "Backspace button press on non-empty display", displayValue: 19, button: BackspaceButton{}, expected: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.button.operateButton(tt.displayValue)

			if err != nil {
				t.Error(err)
			}

			if got != tt.expected {
				t.Errorf("%q: operateButton(%d) = %d, expected %d", tt.name, tt.displayValue, got, tt.expected)
			}
		})
	}
}

func TestReachedValues(t *testing.T) {
	tests := []struct {
		name      string
		buttons   []Button
		maxLength int
		expected  Set[int]
	}{
		{
			name:      "Single number button, pressed max once",
			buttons:   []Button{NumberButton{value: 9}},
			maxLength: 1,
			expected:  NewSet(9),
		},
		{
			name:      "Two number buttons, pressed max once",
			buttons:   []Button{NumberButton{value: 9}, NumberButton{value: 1}},
			maxLength: 1,
			expected:  NewSet(1, 9),
		},
		{
			name:      "Two number buttons, pressed max twice",
			buttons:   []Button{NumberButton{value: 9}, NumberButton{value: 1}},
			maxLength: 2,
			expected:  NewSet(1, 9, 19, 91, 11, 99),
		},
		{
			name:      "Two number buttons, pressed max 3 times",
			buttons:   []Button{NumberButton{value: 9}, NumberButton{value: 1}},
			maxLength: 3,
			expected:  NewSet(1, 9, 11, 99, 19, 91, 111, 119, 191, 199, 991, 911, 919, 999),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculateReachedValues(tt.buttons, tt.maxLength, 0)

			if err != nil {
				t.Error(err)
			}

			if !got.Equals(tt.expected) {
				t.Errorf("%q: calculateReachedValues(..., %d) = \ngot      %s\nexpected %s", tt.name, tt.maxLength, got, tt.expected)
			}
		})
	}
}

func TestSolve1(t *testing.T) {
	tests := []struct {
		name      string
		buttons   []Button
		maxLength int
		expected  int
	}{
		{
			name:      "Single number button, pressed max once",
			buttons:   []Button{NumberButton{value: 9}},
			maxLength: 1,
			expected:  9,
		},
		{
			name:      "Two number buttons, pressed max once",
			buttons:   []Button{NumberButton{value: 9}, NumberButton{value: 1}},
			maxLength: 1,
			expected:  10,
		},
		{
			name:      "Two number buttons, pressed max twice",
			buttons:   []Button{NumberButton{value: 9}, MultiplyButton{value: 2}},
			maxLength: 2,
			expected:  126,
		},
		{
			name:      "Two number buttons, pressed max twice",
			buttons:   []Button{NumberButton{value: 9}, NumberButton{value: 1}},
			maxLength: 2,
			expected:  230,
		},
		{
			name:      "Two number buttons, pressed max 3 times",
			buttons:   []Button{NumberButton{value: 9}, NumberButton{value: 1}},
			maxLength: 3,
			expected:  4670,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Solve(tt.buttons, tt.maxLength, 0)

			if err != nil {
				t.Error(err)
			}

			if got != tt.expected {
				t.Errorf("%q: Solve(..., %d, 0) = got %d, expected %d", tt.name, tt.maxLength, got, tt.expected)
			}
		})
	}
}

func TestSolve2(t *testing.T) {
	tests := []struct {
		name             string
		buttons          []Button
		maxDisplayDigits int
		expected         int
	}{
		{
			name:             "Single number button, pressed once",
			buttons:          []Button{NumberButton{value: 9}},
			maxDisplayDigits: 1,
			expected:         9,
		},
		{
			name:             "Two number buttons, pressed until value is single digit",
			buttons:          []Button{NumberButton{value: 9}, MultiplyButton{value: 2}},
			maxDisplayDigits: 2,
			expected:         234,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Solve(tt.buttons, 0, tt.maxDisplayDigits)

			if err != nil {
				t.Error(err)
			}

			if got != tt.expected {
				t.Errorf("%q: Solve(..., 0, %d) = got %d, expected %d", tt.name, tt.maxDisplayDigits, got, tt.expected)
			}
		})
	}
}

func TestParseButtons(t *testing.T) {
	tests := []struct {
		name     string
		buttons  string
		expected []Button
	}{
		{
			name:     "Single number button",
			buttons:  "[9]",
			expected: []Button{NumberButton{9}},
		},
		{
			name:     "Single multiply button",
			buttons:  "[*9]",
			expected: []Button{MultiplyButton{9}},
		},
		{
			name:     "Single divide button",
			buttons:  "[/9]",
			expected: []Button{DivideButton{9}},
		},
		{
			name:     "Single replace button",
			buttons:  "[9->7]",
			expected: []Button{ReplaceButton{fromValue: 9, toValue: 7}},
		},
		{
			name:     "Single octal button",
			buttons:  "[oct]",
			expected: []Button{OctalButton{}},
		},
		{
			name:     "Single backspace button",
			buttons:  "[bksp]",
			expected: []Button{BackspaceButton{}},
		},
		{
			name:     "Multiple buttons from all type",
			buttons:  "[bksp] [7] [1->3] [*4] [oct] [/7]",
			expected: []Button{BackspaceButton{}, NumberButton{7}, ReplaceButton{fromValue: 1, toValue: 3}, MultiplyButton{4}, OctalButton{}, DivideButton{7}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseButtons(tt.buttons)

			if err != nil {
				t.Error(err)
			}

			if !slices.Equal(got, tt.expected) {
				t.Errorf("%q: parseButtons(%q) = got %d, expected %d", tt.name, tt.buttons, got, tt.expected)
			}
		})
	}
}
