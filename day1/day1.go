package main

import (
	"slices"
	"maps"
	"cmp"
	"os"
	"fmt"
	"bufio"
	"strings"
	"strconv"
)

type Direction int

const MAX_COMMON_IDS_COUNT = 3
const (
	MOST_COMMON Direction = iota
	LEAST_COMMON
)

func (d Direction) String() string {
	switch d {
	case MOST_COMMON:
		return "MOST_COMMON"
	case LEAST_COMMON:
		return "LEAST_COMMON"
	}
	return fmt.Sprintf("Direction(%d)", int(d))
}

func Solve(ids []int, direction Direction) int {
	if len(ids) == 0 {
		return 0
	}

	// key: ID number, value: occurence count
	occurences := make(map[int]int)

	for _, value := range ids {
		occurence, ok := occurences[value]
		if !ok {
			occurences[value] = 1
			continue
		}
		occurences[value] = occurence + 1
	}

	sorted_ids := slices.SortedFunc(maps.Keys(occurences), func(a,b int) int {
		if direction == MOST_COMMON {
			return cmp.Compare(occurences[b], occurences[a])
		}
		return cmp.Compare(occurences[a], occurences[b])
	})

	
	result := 1
	index := 0
	for _,id := range sorted_ids {
		result *= id
		index += 1
		if index == MAX_COMMON_IDS_COUNT {
			break
		}
	}

	return result
}

func loadFromFile(filename string) ([]int, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var ids []int
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		
		if line == "" {
			continue
		}
		
		id, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("Cannot convert line with text %q to integer", line)
		}
		
		ids = append(ids, id)
	}

	return ids, sc.Err()
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Expected a filename argument only")
		os.Exit(1)
	}

	filename := os.Args[1]

	ids, err := loadFromFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	fmt.Println("Part1 solution:", Solve(ids, MOST_COMMON))
	fmt.Println("Part2 solution:", Solve(ids, LEAST_COMMON))
}
