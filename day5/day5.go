package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"iter"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func itoa(n int) string          { return strconv.Itoa(n) }
func atoi(s string) (int, error) { return strconv.Atoi(s) }

type Button interface {
	operateButton(displayValue int) (int, error)
}
type NumberButton struct{ value int }
type MultiplyButton struct{ value int }
type DivideButton struct{ value int }
type ReplaceButton struct {
	fromValue int
	toValue   int
}
type OctalButton struct{}
type BackspaceButton struct{}

type ButtonSequence iter.Seq[[]Button]

type Set[T cmp.Ordered] map[T]struct{}

func (b NumberButton) operateButton(displayValue int) (int, error) {
	return displayValue*10 + b.value, nil
}
func (b MultiplyButton) operateButton(displayValue int) (int, error) {
	return displayValue * b.value, nil
}
func (b DivideButton) operateButton(displayValue int) (int, error) {
	if b.value == 0 {
		return 0, fmt.Errorf("cannot divide the value %d by zero", displayValue)
	}
	return displayValue / b.value, nil
}
func (b ReplaceButton) operateButton(displayValue int) (int, error) {
	return atoi(strings.ReplaceAll(itoa(displayValue), itoa(b.fromValue), itoa(b.toValue)))
}
func (b OctalButton) operateButton(displayValue int) (int, error) {
	return atoi(strconv.FormatInt(int64(displayValue), 8))
}
func (b BackspaceButton) operateButton(displayValue int) (int, error) {
	return displayValue / 10, nil
}

func parseNumberButton(s string) (NumberButton, error) {
	matches := regexp.MustCompile(`\[(\d)\]`).FindStringSubmatch(s)
	if len(matches) == 0 {
		return NumberButton{}, fmt.Errorf("failed to parse button")
	}
	n, err := atoi(matches[1])
	if err != nil {
		return NumberButton{}, err
	}

	return NumberButton{value: n}, nil
}
func parseMultiplyButton(s string) (MultiplyButton, error) {
	matches := regexp.MustCompile(`\[\*(\d)\]`).FindStringSubmatch(s)
	if len(matches) == 0 {
		return MultiplyButton{}, fmt.Errorf("failed to parse button")
	}
	n, err := atoi(matches[1])
	if err != nil {
		return MultiplyButton{}, err
	}

	return MultiplyButton{value: n}, nil
}
func parseDivideButton(s string) (DivideButton, error) {
	matches := regexp.MustCompile(`\[/(\d)\]`).FindStringSubmatch(s)
	if len(matches) == 0 {
		return DivideButton{}, fmt.Errorf("failed to parse button")
	}
	n, err := atoi(matches[1])
	if err != nil {
		return DivideButton{}, err
	}

	return DivideButton{value: n}, nil
}
func parseReplaceButton(s string) (ReplaceButton, error) {
	matches := regexp.MustCompile(`\[(\d)->(\d)\]`).FindStringSubmatch(s)
	if len(matches) == 0 {
		return ReplaceButton{}, fmt.Errorf("failed to parse button")
	}
	from, err := atoi(matches[1])
	if err != nil {
		return ReplaceButton{}, err
	}
	to, err := atoi(matches[2])
	if err != nil {
		return ReplaceButton{}, err
	}

	return ReplaceButton{fromValue: from, toValue: to}, nil
}
func parseOctalButton(s string) (OctalButton, error) {
	ok := regexp.MustCompile(`\[oct\]`).MatchString(s)
	if !ok {
		return OctalButton{}, fmt.Errorf("failed to parse button")
	}
	return OctalButton{}, nil
}
func parseBackspaceButton(s string) (BackspaceButton, error) {
	ok := regexp.MustCompile(`\[bksp\]`).MatchString(s)
	if !ok {
		return BackspaceButton{}, fmt.Errorf("failed to parse button")
	}
	return BackspaceButton{}, nil
}

func NewSet[T cmp.Ordered](items ...T) Set[T] {
	s := make(Set[T], len(items))
	for _, it := range items {
		s[it] = struct{}{}
	}
	return s
}

func (s Set[T]) Add(v T)      { s[v] = struct{}{} }
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }
func (s Set[T]) Equals(s2 Set[T]) bool {
	if len(s) != len(s2) {
		return false
	}
	for v := range s {
		if _, ok := s2[v]; !ok {
			return false
		}
	}
	return true
}
func (s Set[T]) String() string {
	parts := make([]string, 0, len(s))
	for _, v := range slices.Sorted(maps.Keys(s)) {
		parts = append(parts, fmt.Sprint(v))
	}
	return strings.Join(parts, ", ")
}

func calculateButtonSequences(buttons []Button, length int) ButtonSequence {
	return func(yield func([]Button) bool) {
		if length < 0 {
			return
		}
		current := make([]Button, length)

		var gen func(pos int) bool
		gen = func(pos int) bool {
			if pos == length {
				return yield(slices.Clone(current))
			}
			for _, b := range buttons {
				current[pos] = b
				if !gen(pos + 1) {
					return false // consumer stopped early
				}
			}
			return true
		}
		gen(0)
	}
}

func calculateButtonVariations(buttons []Button, maxLength int) ButtonSequence {
	return func(yield func([]Button) bool) {
		for length := 1; length <= maxLength; length++ {
			for buttonSequence := range calculateButtonSequences(buttons, length) {
				if !yield(buttonSequence) {
					return
				}
			}
		}
	}
}

func calculateReachedValues(buttons []Button, maxLength int) (Set[int], error) {
	reachedValues := NewSet[int]()

	for buttonSequence := range calculateButtonVariations(buttons, maxLength) {
		displayValue := 0
		for _, button := range buttonSequence {
			var err error
			displayValue, err = button.operateButton(displayValue)
			if err != nil {
				return nil, err
			}
		}
		reachedValues.Add(displayValue)
	}

	return reachedValues, nil
}

func Solve(buttons []Button, maxLength int) (int, error) {
	sum := 0

	reachedValues, err := calculateReachedValues(buttons, maxLength)
	if err != nil {
		return 0, err
	}

	for n := range reachedValues {
		sum += n
	}

	return sum, nil
}

func parseButtons(s string) ([]Button, error) {
	result := []Button{}

	for _, buttonSegment := range strings.Split(s, " ") {
		var button Button
		var err error

		button, err = parseNumberButton(buttonSegment)
		if err == nil {
			result = append(result, button)
		}

		button, err = parseMultiplyButton(buttonSegment)
		if err == nil {
			result = append(result, button)
		}

		button, err = parseDivideButton(buttonSegment)
		if err == nil {
			result = append(result, button)
		}

		button, err = parseReplaceButton(buttonSegment)
		if err == nil {
			result = append(result, button)
		}

		button, err = parseOctalButton(buttonSegment)
		if err == nil {
			result = append(result, button)
		}

		button, err = parseBackspaceButton(buttonSegment)
		if err == nil {
			result = append(result, button)
		}
	}

	return result, nil
}

func loadFromFile(filename string) (string, error) {
	f, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	if sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		return line, nil
	}

	if err := sc.Err(); err != nil {
		return "", fmt.Errorf("reading the file %q failed: %w", filename, err)
	}

	return "", io.EOF
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Expected a filename argument only")
		os.Exit(1)
	}

	filename := os.Args[1]

	buttonsText, err := loadFromFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	buttons, err := parseButtons(buttonsText)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}

	part1, err := Solve(buttons, 3)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(4)
	}

	fmt.Println("Part1 solution:", part1)
}
