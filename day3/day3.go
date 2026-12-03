package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Cell rune
type Forest struct {
	cells [][]Cell
}

const TREE Cell = '#'
const GROUND Cell = '.'

const NO_INDEX = -1

func parseForest(rows ...string) Forest {
	f := Forest{cells: make([][]Cell, len(rows))}
	for i, row := range rows {
		f.cells[i] = []Cell(row)
	}
	return f
}

func (f Forest) String() string {
	var sb strings.Builder
	sb.WriteByte('\n')
	for i, row := range f.cells {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(string(row))
	}
	return sb.String()
}

func (f Forest) findNextTreePositionInRow(row int, current_position int) int {
	for i := current_position + 1; i < len(f.cells[row]); i++ {
		if f.hasTreeAt(row, i) {
			return i
		}
	}

	return NO_INDEX
}

func (f Forest) hasTreeAt(x, y int) bool {
	if 0 <= x && x < len(f.cells) && 0 <= y && y < len(f.cells[x]) {
		return f.cells[x][y] == TREE
	}

	return false
}

func Solve(forest Forest) int {

	count := 0
	forest_size := len(forest.cells)

	/*
		Square coordinates:
		  [row][column]         [row][right_column]
		  [bottom_row][column]  [bottom_row][right_column]
	*/
	for row := range forest_size {
		for column := range forest_size {
			if forest.hasTreeAt(row, column) {
				for right_column := forest.findNextTreePositionInRow(row, column); right_column != NO_INDEX; right_column = forest.findNextTreePositionInRow(row, right_column) {
					bottom_row := row + right_column - column

					if forest.hasTreeAt(bottom_row, column) && forest.hasTreeAt(bottom_row, right_column) {
						count += 1
					}
				}
			}
		}
	}

	return count
}

func loadFromFile(filename string) (Forest, error) {
	f, err := os.Open(filename)
	if err != nil {
		return Forest{}, err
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
		return Forest{}, fmt.Errorf("reading the file %q failed: %w", filename, err)
	}

	return parseForest(rows...), nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Expected a filename argument only")
		os.Exit(1)
	}

	filename := os.Args[1]

	forest, err := loadFromFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	fmt.Println("Part1 solution:", Solve(forest))
}
