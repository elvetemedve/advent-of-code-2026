package main

import (
	"bufio"
	"fmt"
	"iter"
	"os"
	"slices"
	"strings"
)

// Possible colors: red (r), orange (o), yellow (y), green (g), blue (b), and violet (v)
const UNREADABLE_SYMBOL rune = '?'

func isFullMatch(repeatPattern string, barcodeFragment string) bool {
	barcode := []rune(barcodeFragment)
	pattern := []rune(repeatPattern)
	patternLength := len(pattern)

	for i := range len(barcode) {
		pi := i % patternLength
		if pattern[pi] == UNREADABLE_SYMBOL && barcode[i] != UNREADABLE_SYMBOL {
			pattern[pi] = barcode[i]
		}
		if pattern[pi] != barcode[i] && barcode[i] != UNREADABLE_SYMBOL {
			return false
		}
	}

	return true
}

func CalculateCost(barcode string) int {
	barcodeLength := len(barcode)

	for i := 1; i < barcodeLength; i++ {
		repeatPattern := barcode[0:i]
		if isFullMatch(repeatPattern, barcode[i:barcodeLength]) {
			return len(repeatPattern)
		}
	}

	return len(barcode)
}

func Solve(barcodes iter.Seq[string]) int {
	sum := 0

	for barcode := range barcodes {
		sum += CalculateCost(barcode)
	}

	return sum
}

func loadFromFile(filename string) ([]string, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	var rows []string
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())

		if line == "" {
			continue
		}

		rows = append(rows, line)
	}

	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading the file %q failed: %w", filename, err)
	}

	return rows, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Expected a filename argument only")
		os.Exit(1)
	}

	filename := os.Args[1]

	barcodes, err := loadFromFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	fmt.Println("Part1 solution:", Solve(slices.Values(barcodes)))
	fmt.Println("Part2 solution:", Solve(slices.Values([]string{strings.Join(barcodes, "")})))
}
