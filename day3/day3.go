package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Cell rune
type Forest struct {
	cells [][]Cell
}
type Point struct {
	X int
	Y int
}

const TREE Cell = '#'
const GROUND Cell = '.'
const WITHOUT_ROTATION = false
const WITH_ROTATION = true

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

func (f Forest) getTreeCoordinates() []Point {
	return slices.Collect(func(yield func(Point) bool) {
		for x := range len(f.cells) {
			for y := range len(f.cells[x]) {
				if f.hasTreeAt(x, y) {
					yield(Point{x, y})
				}
			}
		}
	})
}

func (f Forest) hasTreeAt(x, y int) bool {
	if 0 <= x && x < len(f.cells) && 0 <= y && y < len(f.cells[x]) {
		return f.cells[x][y] == TREE
	}

	return false
}

func Solve(forest Forest, withRotation bool) int {
	pointPairFilter := func(dx, dy int) bool { return dx == 0 && dy > 0 }
	if withRotation {
		pointPairFilter = func(dx, dy int) bool { return dx >= 0 && dy > 0 }
	}
	count := 0
	for _, p1 := range forest.getTreeCoordinates() {
		for _, p2 := range forest.getTreeCoordinates() {
			if p1 == p2 {
				continue
			}

			/*
				Direction groups:
					1. dx >= 0, dy >  0 right, right and down
					2. dx >  0, dy <= 0 down, down and left
					3. dx <= 0, dy <  0 left, left and up
					4. dx <  0, dy >= 0 up, up and right
			*/
			dx := p2.X - p1.X
			dy := p2.Y - p1.Y

			if pointPairFilter(dx, dy) {
				p3 := Point{p1.X + dy, p1.Y - dx}
				p4 := Point{p2.X + dy, p2.Y - dx}
				if forest.hasTreeAt(p3.X, p3.Y) && forest.hasTreeAt(p4.X, p4.Y) {
					count += 1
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

	fmt.Println("Part1 solution:", Solve(forest, WITHOUT_ROTATION))
	fmt.Println("Part2 solution:", Solve(forest, WITH_ROTATION))
}
