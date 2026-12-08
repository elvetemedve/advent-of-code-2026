package main

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const INF = math.MaxInt

type AdjacencyList map[int][]int
type DistGraph [][]int

type Coordinate struct {
	x int
	y int
}

// ShortestPaths returns dist[i][j]: the number of edges on the shortest path
// from i to j, or INF if j is unreachable from i.
func ShortestPaths(adj AdjacencyList) DistGraph {
	size := -1
	for k := range adj {
		size = max(size, k)
	}
	size += 1

	dist := make([][]int, size)
	for src := 0; src < size; src++ {
		dist[src] = bfs(adj, src, size)
	}
	return dist
}

func bfs(adj AdjacencyList, src int, size int) []int {
	dist := make([]int, size)
	for i := range dist {
		dist[i] = INF
	}
	dist[src] = 0

	queue := []int{src}
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for _, v := range adj[u] {
			if dist[v] == INF {
				dist[v] = dist[u] + 1
				queue = append(queue, v)
			}
		}
	}
	return dist
}

func findCenterNode(graph DistGraph) int {
	center := -1
	minSum := INF

	for row := range graph {
		sum := 0
		for _, n := range graph[row] {
			if n == INF {
				continue
			}
			sum += n
		}

		if sum < minSum && sum > 0 {
			minSum = sum
			center = row
		}
	}

	return center
}

func Solve(adj AdjacencyList) int {
	distGraph := ShortestPaths(adj)

	return findCenterNode(distGraph)
}

func manhattanDistance(p1, p2 Coordinate) int {
	var abs = func(n int) int {
		if n < 0 {
			return -n
		}
		return n
	}

	return abs(p2.x-p1.x) + abs(p2.y-p1.y)
}

func mapGraphToCoordinates(adj AdjacencyList, initialAnchors map[int]Coordinate) (map[int]Coordinate, error) {
	dist := ShortestPaths(adj)
	anchors := maps.Clone(initialAnchors)

	var isExactDistanceFromAllAnchors = func(point int, c Coordinate) bool {
		isValid := true
		for anchor, anchorCoordinate := range anchors {
			isValid = isValid && dist[anchor][point] == manhattanDistance(c, anchorCoordinate)
		}
		return isValid
	}

	var getNeighborCandidates = func(neighborPoint, point int) []Coordinate {
		c := anchors[neighborPoint]
		possible := []Coordinate{
			{c.x + 1, c.y}, {c.x, c.y + 1},
			{c.x - 1, c.y}, {c.x, c.y - 1},
		}

		candidates := []Coordinate{}
		for _, coordinate := range possible {
			isFreeCoordinate := true
			for _, anchorCoordinate := range anchors {
				if anchorCoordinate == coordinate {
					isFreeCoordinate = false
				}
			}
			if isFreeCoordinate && isExactDistanceFromAllAnchors(point, coordinate) {
				candidates = append(candidates, coordinate)
			}
		}

		return candidates
	}

	for len(anchors) < len(adj) {
		bestCandidates := make(map[int][]Coordinate)
		for point := range adj {
			_, ok := anchors[point]
			if ok {
				continue
			}

			for _, neighborPoint := range adj[point] {
				_, ok := anchors[neighborPoint]
				if ok {
					candidates := getNeighborCandidates(neighborPoint, point)
					if len(candidates) == 0 {
						return nil, fmt.Errorf("cannot decide where to place the node: %d", point)
					}

					_, ok := bestCandidates[point]
					if !ok || len(candidates) < len(bestCandidates[point]) {
						bestCandidates[point] = candidates
					}
				}
			}
		}

		for point, coordinates := range bestCandidates {
			if len(coordinates) == 1 {
				anchors[point] = coordinates[0]
			}
		}
	}

	return anchors, nil
}

func Solve2(adj AdjacencyList) (Coordinate, error) {
	initialAnchors := map[int]Coordinate{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}
	nodeId := 2026

	mappedCoordinates, err := mapGraphToCoordinates(adj, initialAnchors)
	if err != nil {
		return Coordinate{}, err
	}

	c, ok := mappedCoordinates[nodeId]
	if !ok {
		return Coordinate{}, fmt.Errorf("node with id %d has no coordinate.", nodeId)
	}

	return c, nil
}

func parseInput(input ...string) (AdjacencyList, error) {
	maxNodeId := -1
	re := regexp.MustCompile(`(\d+)-(.+)`)
	for _, line := range input {
		match := re.FindStringSubmatch(strings.TrimSpace(line))
		if len(match) != 3 {
			return nil, fmt.Errorf("cannot parse the line: %q", line)
		}

		nodeId, err := strconv.Atoi(match[1])
		if err != nil {
			return nil, err
		}

		if nodeId > maxNodeId {
			maxNodeId = nodeId
		}
	}

	adj := make(AdjacencyList, maxNodeId+1)

	for _, line := range input {
		match := re.FindStringSubmatch(strings.TrimSpace(line))
		if len(match) != 3 {
			return nil, fmt.Errorf("cannot parse the line: %q", line)
		}

		node, err := strconv.Atoi(match[1])
		if err != nil {
			return nil, err
		}

		for _, s := range strings.Split(match[2], ",") {
			neighbor, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil {
				return nil, err
			}
			adj[node] = append(adj[node], neighbor)
			adj[neighbor] = append(adj[neighbor], node)
		}
	}

	for u := range adj { // u is the index (slice) or the key (map)
		slices.Sort(adj[u])
		adj[u] = slices.Compact(adj[u])
	}

	return adj, nil
}

func loadFromFile(filename string) (AdjacencyList, error) {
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

	adj, err := parseInput(rows...)
	if err != nil {
		return nil, err
	}

	return adj, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Expected a filename argument only")
		os.Exit(1)
	}

	filename := os.Args[1]

	adj, err := loadFromFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	fmt.Println("Part1 solution:", Solve(adj))

	result, err := Solve2(adj)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}
	fmt.Printf("Part2 solution: %d,%d\n", result.x, result.y)
}
