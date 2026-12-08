package main

import (
	"maps"
	"slices"
	"testing"
)

func TestShortestPath(t *testing.T) {
	tests := []struct {
		name     string
		graph    AdjacencyList
		expected DistGraph
	}{
		{
			// 4--9--2
			// |  |  |
			// 1--6--5
			// |  |  |
			// 3--8--7
			name: "Graph with 9 nodes",
			graph: AdjacencyList{
				1: {3, 4, 6},
				2: {5, 9},
				3: {1, 8},
				4: {1, 9},
				5: {2, 6, 7},
				6: {1, 5, 8, 9},
				7: {5, 8},
				8: {3, 6, 7},
				9: {2, 4, 6},
			},
			expected: DistGraph{
				0: {0, INF, INF, INF, INF, INF, INF, INF, INF, INF},
				1: {INF, 0, 3, 1, 1, 2, 1, 3, 2, 2},
				2: {INF, 3, 0, 4, 2, 1, 2, 2, 3, 1},
				3: {INF, 1, 4, 0, 2, 3, 2, 2, 1, 3},
				4: {INF, 1, 2, 2, 0, 3, 2, 4, 3, 1},
				5: {INF, 2, 1, 3, 3, 0, 1, 1, 2, 2},
				6: {INF, 1, 2, 2, 2, 1, 0, 2, 1, 1},
				7: {INF, 3, 2, 2, 4, 1, 2, 0, 1, 3},
				8: {INF, 2, 3, 1, 3, 2, 1, 1, 0, 2},
				9: {INF, 2, 1, 3, 1, 2, 1, 3, 2, 0},
			},
		},
		{
			// 7--2--5
			name: "Graph with 3 nodes",
			graph: AdjacencyList{
				2: {5, 7},
				5: {2},
				7: {2},
			},
			expected: DistGraph{
				0: {0, INF, INF, INF, INF, INF, INF, INF},
				1: {INF, 0, INF, INF, INF, INF, INF, INF},
				2: {INF, INF, 0, INF, INF, 1, INF, 1},
				3: {INF, INF, INF, 0, INF, INF, INF, INF},
				4: {INF, INF, INF, INF, 0, INF, INF, INF},
				5: {INF, INF, 1, INF, INF, 0, INF, 2},
				6: {INF, INF, INF, INF, INF, INF, 0, INF},
				7: {INF, INF, 1, INF, INF, 2, INF, 0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShortestPaths(tt.graph)

			if !slices.EqualFunc(got, tt.expected, slices.Equal[[]int]) {
				t.Errorf("ShortestPaths(...) =\ngot      %v\nexpected %v", got, tt.expected)
			}
		})
	}
}

func TestFindCenterNode(t *testing.T) {
	tests := []struct {
		name     string
		graph    DistGraph
		expected int
	}{
		{
			// 4--9--2
			// |  |  |
			// 1--6--5
			// |  |  |
			// 3--8--7
			name: "Graph with 9 nodes",
			graph: DistGraph{
				0: {0, INF, INF, INF, INF, INF, INF, INF, INF, INF},
				1: {INF, 0, 3, 1, 1, 2, 1, 3, 2, 2},
				2: {INF, 3, 0, 4, 2, 1, 2, 2, 3, 1},
				3: {INF, 1, 4, 0, 2, 3, 2, 2, 1, 3},
				4: {INF, 1, 2, 2, 0, 3, 2, 4, 3, 1},
				5: {INF, 2, 1, 3, 3, 0, 1, 1, 2, 2},
				6: {INF, 1, 2, 2, 2, 1, 0, 2, 1, 1},
				7: {INF, 3, 2, 2, 4, 1, 2, 0, 1, 3},
				8: {INF, 2, 3, 1, 3, 2, 1, 1, 0, 2},
				9: {INF, 2, 1, 3, 1, 2, 1, 3, 2, 0},
			},
			expected: 6,
		},
		{
			// 7--2--5
			name: "Graph with 3 nodes",
			graph: DistGraph{
				0: {0, INF, INF, INF, INF, INF, INF, INF},
				1: {INF, 0, INF, INF, INF, INF, INF, INF},
				2: {INF, INF, 0, INF, INF, 1, INF, 1},
				3: {INF, INF, INF, 0, INF, INF, INF, INF},
				4: {INF, INF, INF, INF, 0, INF, INF, INF},
				5: {INF, INF, 1, INF, INF, 0, INF, 2},
				6: {INF, INF, INF, INF, INF, INF, 0, INF},
				7: {INF, INF, 1, INF, INF, 2, INF, 0},
			},
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findCenterNode(tt.graph)

			if got != tt.expected {
				t.Errorf("findCenterNode(...) = got %d, expected %d", got, tt.expected)
			}
		})
	}
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected AdjacencyList
	}{
		{
			// 4--9--2
			// |  |  |
			// 1--6--5
			// |  |  |
			// 3--8--7
			name: "Graph with 9 nodes",
			input: []string{
				"7-8",
				"6-9,8",
				"1-4,6",
				"5-7,6,2",
				"9-2,4",
				"3-1",
				"8-3",
			},
			expected: AdjacencyList{
				1: {3, 4, 6},
				2: {5, 9},
				3: {1, 8},
				4: {1, 9},
				5: {2, 6, 7},
				6: {1, 5, 8, 9},
				7: {5, 8},
				8: {3, 6, 7},
				9: {2, 4, 6},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseInput(tt.input...)

			if err != nil {
				t.Error(err)
			}

			if !maps.EqualFunc(got, tt.expected, slices.Equal[[]int]) {
				t.Errorf("parseInput(...) = got %d, expected %d", got, tt.expected)
			}
		})
	}
}

func TestMapGraphToCoordinates(t *testing.T) {
	tests := []struct {
		name           string
		adj            AdjacencyList
		dist           DistGraph
		initialAnchors map[int]Coordinate
		expected       map[int]Coordinate
	}{
		{
			// 4--9--2
			// |  |  |
			// 1--6--5
			// |  |  |
			// 3--8--7
			name: "Graph with 9 nodes",
			adj: AdjacencyList{
				1: {3, 4, 6},
				2: {5, 9},
				3: {1, 8},
				4: {1, 9},
				5: {2, 6, 7},
				6: {1, 5, 8, 9},
				7: {5, 8},
				8: {3, 6, 7},
				9: {2, 4, 6},
			},
			initialAnchors: map[int]Coordinate{
				1: {11, 20},
				2: {10, 22},
				3: {12, 20},
			},
			expected: map[int]Coordinate{
				1: {11, 20},
				2: {10, 22},
				3: {12, 20},
				4: {10, 20},
				5: {11, 22},
				6: {11, 21},
				7: {12, 22},
				8: {12, 21},
				9: {10, 21},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := mapGraphToCoordinates(tt.adj, tt.initialAnchors)

			if err != nil {
				t.Error(err)
			}

			if !maps.Equal(got, tt.expected) {
				t.Errorf("mapGraphToCoordinates(...) = got %v, expected %v", got, tt.expected)
			}
		})
	}
}
