package main

import (
	"slices"
	"testing"
)

func TestParseInstruction(t *testing.T) {
	tests := []struct {
		name        string
		instruction string
		expected    instruction
	}{
		{
			name:        "A coordinate instruction",
			instruction: "X is at 123,456",
			expected:    coordinateInstruction{locationName: locationName("X"), coordinate: coordinate{123, 456}},
		},
		{
			name:        "A distance instruction",
			instruction: "Y is -2,+8 from X",
			expected:    distanceInstruction{locationName: locationName("Y"), coordinate: coordinate{-2, 8}, fromLocationName: locationName("X")},
		},
		{
			name:        "A between instruction",
			instruction: "Z is between X and Y",
			expected:    betweenInstruction{locationName: locationName("Z"), start: locationName("X"), end: locationName("Y")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseInstruction(tt.instruction)

			if err != nil {
				t.Fatal(err)
			}

			if got != tt.expected {
				t.Errorf("parseInstruction(%q) = got %v, expected %v", tt.instruction, got, tt.expected)
			}
		})
	}
}

func TestResolver(t *testing.T) {
	tests := []struct {
		name                    string
		instructions            []instruction
		startLocation           locationName
		expectedDependencyCount int
	}{
		{
			name: "Single instruction",
			instructions: []instruction{
				coordinateInstruction{locationName: locationName("X"), coordinate: coordinate{123, 456}},
			},
			startLocation:           locationName("X"),
			expectedDependencyCount: 1,
		},
		{
			name: "Two instructions, one dependent",
			instructions: []instruction{
				distanceInstruction{locationName: locationName("Y"), coordinate: coordinate{-2, 8}, fromLocationName: locationName("X")},
				coordinateInstruction{locationName: locationName("X"), coordinate: coordinate{123, 456}},
			},
			startLocation:           locationName("Y"),
			expectedDependencyCount: 2,
		},
		{
			name: "Four instructions, three dependents",
			instructions: []instruction{
				distanceInstruction{locationName: locationName("Y"), coordinate: coordinate{-2, 8}, fromLocationName: locationName("X")},
				betweenInstruction{locationName: locationName("X"), start: locationName("Z1"), end: locationName("Z2")},
				coordinateInstruction{locationName: locationName("Z2"), coordinate: coordinate{7, 8}},
				coordinateInstruction{locationName: locationName("Z1"), coordinate: coordinate{9, 10}},
			},
			startLocation:           locationName("Y"),
			expectedDependencyCount: 4,
		},
		{
			name: "Three used instructions, rest is irrelevant",
			instructions: []instruction{
				distanceInstruction{locationName: locationName("Y"), coordinate: coordinate{-2, 8}, fromLocationName: locationName("X")},
				distanceInstruction{locationName: locationName("X"), coordinate: coordinate{5, 15}, fromLocationName: locationName("Z")},
				coordinateInstruction{locationName: locationName("Z"), coordinate: coordinate{7, 8}},
				betweenInstruction{locationName: locationName("UNUSED1"), start: locationName("UNUSED2"), end: locationName("UNUSED3")},
				coordinateInstruction{locationName: locationName("UNUSED2"), coordinate: coordinate{13, 9}},
				coordinateInstruction{locationName: locationName("UNUSED3"), coordinate: coordinate{17, 21}},
			},
			startLocation:           locationName("Y"),
			expectedDependencyCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			resolver := newResolver(tt.instructions)
			root := newDependencyNode(tt.startLocation)
			rootDependencies := []locationName{tt.startLocation}
			resolver.resolveDependencies(rootDependencies, root)

			got := len(resolver.nodes)
			if got != tt.expectedDependencyCount {
				t.Errorf("resolver.resolveDependencies(...): got %d, expected %d", got, tt.expectedDependencyCount)
			}
		})
	}
}

func TestWalkLeavesUp(t *testing.T) {
	tests := []struct {
		name              string
		instructions      []instruction
		startLocation     locationName
		expectedWalkOrder []locationName
	}{
		{
			name: "Four instructions, three dependents",
			instructions: []instruction{
				distanceInstruction{locationName: locationName("Y"), coordinate: coordinate{-2, 8}, fromLocationName: locationName("X")},
				betweenInstruction{locationName: locationName("X"), start: locationName("Z1"), end: locationName("Z2")},
				coordinateInstruction{locationName: locationName("Z2"), coordinate: coordinate{7, 8}},
				coordinateInstruction{locationName: locationName("Z1"), coordinate: coordinate{9, 10}},
			},
			startLocation: locationName("Y"),
			expectedWalkOrder: []locationName{
				locationName("Z1"),
				locationName("Z2"),
				locationName("X"),
				locationName("Y"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			resolver := newResolver(tt.instructions)
			root := newDependencyNode(tt.startLocation)
			rootDependencies := []locationName{tt.startLocation}
			resolver.resolveDependencies(rootDependencies, root)

			node, err := resolver.getDependencyNode(tt.startLocation)
			if err != nil {
				t.Fatal(err)
			}

			got := []locationName{}

			node.walkLeavesUp(func(node *dependencyNode) error {
				got = append(got, node.name)
				return nil
			})

			if !slices.Equal(got, tt.expectedWalkOrder) {
				t.Errorf("dependencyNode.walkLeavesUp(...): got %v, expected %v", got, tt.expectedWalkOrder)
			}
		})
	}
}

func TestResolveCoordinate(t *testing.T) {
	tests := []struct {
		name          string
		instructions  []instruction
		startLocation locationName
		expected      coordinate
	}{
		{
			name: "Four instructions, three dependents",
			instructions: []instruction{
				distanceInstruction{locationName: locationName("Y"), coordinate: coordinate{-2, 8}, fromLocationName: locationName("X")},
				betweenInstruction{locationName: locationName("X"), start: locationName("Z1"), end: locationName("Z2")},
				coordinateInstruction{locationName: locationName("Z2"), coordinate: coordinate{7, 8}},
				coordinateInstruction{locationName: locationName("Z1"), coordinate: coordinate{9, 10}},
			},
			startLocation: locationName("Y"),
			expected:      coordinate{6, 17},
		},
		{
			name: "Another four instructions",
			instructions: []instruction{
				distanceInstruction{locationName: locationName("Y"), coordinate: coordinate{-2, 8}, fromLocationName: locationName("X")},
				betweenInstruction{locationName: locationName("X"), start: locationName("Z1"), end: locationName("Z2")},
				coordinateInstruction{locationName: locationName("Z2"), coordinate: coordinate{7, 20}},
				coordinateInstruction{locationName: locationName("Z1"), coordinate: coordinate{9, 10}},
			},
			startLocation: locationName("Y"),
			expected:      coordinate{6, 23},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			resolver := newResolver(tt.instructions)
			root := newDependencyNode(tt.startLocation)
			rootDependencies := []locationName{tt.startLocation}
			resolver.resolveDependencies(rootDependencies, root)

			if err := root.walkLeavesUp(resolver.resolveCoordinate); err != nil {
				t.Fatal(err)
			}

			got, err := resolver.getCoordinateByLocation(tt.startLocation)
			if err != nil {
				t.Fatal(err)
			}

			if got != tt.expected {
				t.Errorf("resolver.getCoordinateByLocation(%q) = got %v, expected %v", tt.startLocation, got, tt.expected)
			}
		})
	}
}
