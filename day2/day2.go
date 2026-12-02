package main

import (
	"os"
	"fmt"
	"bufio"
	"strings"
	"slices"
	"cmp"
)


// red (r), orange (o), yellow (y), green (g), blue (b), and violet (v)
const WAYPOINTS = "roygbv"

// The start position is red, so the next longest distance is another red. This makes 'r' must go first.
// Next longest distance is the 'v', so it must be the second option. This defines the sort order.
const TRANSFORM_WAYPOINTS = "rvbgyo"

func positiveMod (a, b int) int {
	return ((a % b) + b) % b
}

func Solve(program string) int {

	var waypoint_map = map[rune]int{}
	for index, waypoint := range WAYPOINTS {
		waypoint_map[waypoint] = index
	}

	waypoints_length := len(WAYPOINTS)
	current_position := 0
	total_distance := 0

	for _, waypoint := range program {
		total_distance += positiveMod(waypoint_map[waypoint] - current_position - 1, waypoints_length) + 1
		current_position = waypoint_map[waypoint]
	}

	return total_distance
}

func Transform(program string) string {
	letters := []rune(program)

	slices.SortFunc(letters, compareByAlphabet(TRANSFORM_WAYPOINTS))

	return string(letters)
}

func compareByAlphabet(alphabet string) func(a, b rune) int {
	rank := make(map[rune]int, len(alphabet))
	for i, r := range []rune(alphabet) {
		rank[r] = i
	}
	return func(a, b rune) int {
		ra, okA := rank[a]
		rb, okB := rank[b]
		switch {
		case okA && okB:
			return cmp.Compare(ra, rb)
		case okA:
			return -1
		case okB:
			return 1
		}
		return cmp.Compare(a, b)
	}
}

func loadFromFile(filename string) (string, error) {
	f, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		
		if line == "" {
			continue
		}
		
		return line, nil
	}

	return "", sc.Err()
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Expected a filename argument only")
		os.Exit(1)
	}

	filename := os.Args[1]

	program, err := loadFromFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	fmt.Println("Part1 solution:", Solve(program))
	fmt.Println("Part2 solution:", Solve(Transform(program)))
}
