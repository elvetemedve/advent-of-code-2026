package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func atoi(s string) (int, error) { return strconv.Atoi(s) }

type locationName string
type coordinate struct {
	x int
	y int
}
type point struct{ x, y float64 }
type locationPositions map[locationName]point
type instruction interface {
	Location() locationName
	AllLocations() []locationName
	Dependencies() []locationName
	CalculateCoordinate(locations map[locationName]coordinate) (coordinate, error)
	Approximate(positions locationPositions, omega float64) float64
}
type baseInstruction struct {
	locationName locationName
}
type coordinateInstruction struct {
	baseInstruction
	coordinate coordinate
}
type distanceInstruction struct {
	baseInstruction
	fromLocationName locationName
	coordinate       coordinate
}
type betweenInstruction struct {
	baseInstruction
	start, end locationName
}

type dependencyNode struct {
	name       locationName
	dependents []*dependencyNode
}
type resolver struct {
	instructions map[locationName]instruction
	nodes        map[locationName]*dependencyNode
	locations    map[locationName]coordinate
}

func (l locationPositions) adjust(name locationName, dx, dy float64) {
	p := l[name]
	l[name] = point{p.x + dx, p.y + dy}
}

func (i baseInstruction) Location() locationName {
	return i.locationName
}
func (i coordinateInstruction) Dependencies() []locationName {
	return []locationName{}
}
func (i coordinateInstruction) CalculateCoordinate(locations map[locationName]coordinate) (coordinate, error) {
	return i.coordinate, nil
}
func (i coordinateInstruction) AllLocations() []locationName {
	return []locationName{i.locationName}
}
func (i coordinateInstruction) Approximate(positions locationPositions, omega float64) float64 {
	positions[i.locationName] = point{float64(i.coordinate.x), float64(i.coordinate.y)}
	return 0.0
}

func (i distanceInstruction) Dependencies() []locationName {
	return []locationName{i.fromLocationName}
}
func (i distanceInstruction) CalculateCoordinate(locations map[locationName]coordinate) (coordinate, error) {
	fromCoordinate, ok := locations[i.fromLocationName]
	if !ok {
		return coordinate{}, fmt.Errorf("unresolved from location %q for %q", i.fromLocationName, i.locationName)
	}

	return coordinate{
		x: i.coordinate.x + fromCoordinate.x,
		y: i.coordinate.y + fromCoordinate.y,
	}, nil
}
func (i distanceInstruction) AllLocations() []locationName {
	return []locationName{i.locationName, i.fromLocationName}
}
func (i distanceInstruction) Approximate(positions locationPositions, omega float64) float64 {
	currentPos, fromPos := positions[i.locationName], positions[i.fromLocationName]

	rx, ry := currentPos.x-float64(i.coordinate.x)-fromPos.x, currentPos.y-float64(i.coordinate.y)-fromPos.y

	positions.adjust(i.locationName, -omega*rx/2, -omega*ry/2)
	positions.adjust(i.fromLocationName, omega*rx/2, omega*ry/2)

	return max(math.Abs(rx), math.Abs(ry))
}

func (i betweenInstruction) Dependencies() []locationName {
	return []locationName{i.start, i.end}
}
func (i betweenInstruction) CalculateCoordinate(locations map[locationName]coordinate) (coordinate, error) {
	startCoordinate, ok := locations[i.start]
	if !ok {
		return coordinate{}, fmt.Errorf("unresolved start location %q for %q", i.start, i.locationName)
	}
	endCoordinate, ok := locations[i.end]
	if !ok {
		return coordinate{}, fmt.Errorf("unresolved end location %q for %q", i.end, i.locationName)
	}

	return coordinate{
		x: (startCoordinate.x + endCoordinate.x) / 2,
		y: (startCoordinate.y + endCoordinate.y) / 2,
	}, nil
}
func (i betweenInstruction) AllLocations() []locationName {
	return []locationName{i.locationName, i.start, i.end}
}
func (i betweenInstruction) Approximate(positions locationPositions, omega float64) float64 {
	currentPos, startPos, endPos := positions[i.locationName], positions[i.start], positions[i.end]

	rx, ry := currentPos.x-(startPos.x+endPos.x)/2, currentPos.y-(startPos.y+endPos.y)/2

	positions.adjust(i.locationName, -omega*2*rx/3, -omega*2*ry/3)
	positions.adjust(i.start, omega*rx/3, omega*ry/3)
	positions.adjust(i.end, omega*rx/3, omega*ry/3)

	return max(math.Abs(rx), math.Abs(ry))
}

func newDependencyNode(name locationName) *dependencyNode {
	return &dependencyNode{name: name}
}

func newResolver(instructions []instruction) *resolver {
	r := &resolver{
		instructions: make(map[locationName]instruction, len(instructions)),
		nodes:        make(map[locationName]*dependencyNode),
		locations:    make(map[locationName]coordinate, len(instructions)),
	}
	for _, ins := range instructions {
		r.instructions[ins.Location()] = ins
	}
	return r
}

func newLocationPositions(instructions []instruction) *locationPositions {
	// set all locations to a random starting position
	startPoint := point{x: 0, y: 0}
	positions := make(locationPositions)
	for _, instruction := range instructions {
		for _, name := range instruction.AllLocations() {
			positions[name] = startPoint
		}
	}
	return &positions
}

func (n *dependencyNode) addDependent(dep *dependencyNode) {
	n.dependents = append(n.dependents, dep)
}

func (n *dependencyNode) walkLeavesUp(visit func(*dependencyNode) error) error {
	visited := make(map[*dependencyNode]bool)

	var walk func(*dependencyNode) error
	walk = func(node *dependencyNode) error {
		if visited[node] {
			return nil
		}
		visited[node] = true

		for _, child := range node.dependents {
			if err := walk(child); err != nil {
				return err
			}
		}
		return visit(node)
	}

	return walk(n)
}

func (r *resolver) resolveDependencies(dependencies []locationName, parentNode *dependencyNode) {
	for _, name := range dependencies {
		node, seen := r.nodes[name]
		if !seen {
			node = newDependencyNode(name)
			r.nodes[name] = node

			if instruction, ok := r.instructions[name]; ok {
				r.resolveDependencies(instruction.Dependencies(), node)
			}
		}
		parentNode.addDependent(node)
	}
}

func (r *resolver) getCoordinateByLocation(name locationName) (coordinate, error) {
	if c, ok := r.locations[name]; ok {
		return c, nil
	}

	return coordinate{}, fmt.Errorf("coordinate has not been resolved for location %q", name)
}

func (r *resolver) getDependencyNode(name locationName) (*dependencyNode, error) {
	if n, ok := r.nodes[name]; ok {
		return n, nil
	}

	return nil, fmt.Errorf("unresolved dependency for location name %q", name)
}

func (r *resolver) resolveCoordinate(node *dependencyNode) error {
	if _, ok := r.locations[node.name]; ok {
		return nil
	}

	instruction, ok := r.instructions[node.name]
	if !ok {
		return fmt.Errorf("no instruction for location %q", node.name)
	}

	coordinate, err := instruction.CalculateCoordinate(r.locations)
	if err != nil {
		return err
	}

	r.locations[node.name] = coordinate

	return nil
}

func parseCoordinateInstruction(s string) (coordinateInstruction, error) {
	matches := regexp.MustCompile(`([A-Z]+) is at (\d+),(\d+)`).FindStringSubmatch(s)
	if len(matches) != 4 {
		return coordinateInstruction{}, fmt.Errorf("failed to parse instruction")
	}
	x, err := atoi(matches[2])
	if err != nil {
		return coordinateInstruction{}, err
	}
	y, err := atoi(matches[3])
	if err != nil {
		return coordinateInstruction{}, err
	}

	return coordinateInstruction{locationName: locationName(matches[1]), coordinate: coordinate{x, y}}, nil
}

func parseDistanceInstruction(s string) (distanceInstruction, error) {
	matches := regexp.MustCompile(`([A-Z]+) is ([+-]\d+),([+-]\d+) from ([A-Z]+)`).FindStringSubmatch(s)
	if len(matches) != 5 {
		return distanceInstruction{}, fmt.Errorf("failed to parse instruction")
	}
	x, err := atoi(matches[2])
	if err != nil {
		return distanceInstruction{}, err
	}
	y, err := atoi(matches[3])
	if err != nil {
		return distanceInstruction{}, err
	}

	return distanceInstruction{locationName: locationName(matches[1]), coordinate: coordinate{x, y}, fromLocationName: locationName(matches[4])}, nil
}

func parseBetweenInstruction(s string) (betweenInstruction, error) {
	matches := regexp.MustCompile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`).FindStringSubmatch(s)
	if len(matches) != 4 {
		return betweenInstruction{}, fmt.Errorf("failed to parse instruction")
	}

	return betweenInstruction{locationName: locationName(matches[1]), start: locationName(matches[2]), end: locationName(matches[3])}, nil
}

func parseInstruction(instructionText string) (instruction, error) {
	if instruction, err := parseCoordinateInstruction(instructionText); err == nil {
		return instruction, nil
	}

	if instruction, err := parseDistanceInstruction(instructionText); err == nil {
		return instruction, nil
	}

	if instruction, err := parseBetweenInstruction(instructionText); err == nil {
		return instruction, nil
	}

	return nil, fmt.Errorf("unrecognized instruction: %q", instructionText)
}

func Solve(startLocation locationName, instructions []instruction) (coordinate, error) {
	resolver := newResolver(instructions)
	root := newDependencyNode(startLocation)
	rootDependencies := []locationName{startLocation}
	resolver.resolveDependencies(rootDependencies, root)

	if err := root.walkLeavesUp(resolver.resolveCoordinate); err != nil {
		return coordinate{}, err
	}

	c, err := resolver.getCoordinateByLocation(startLocation)
	if err != nil {
		return coordinate{}, err
	}

	return c, nil
}

func Solve2(target locationName, instructions []instruction) (coordinate, error) {
	positions := newLocationPositions(instructions)
	settled := false

	// To avoid infinite loop, set a max iterations count.
	const MAX_ITERATIONS = 1_000_000
	for sweep := 0; sweep < MAX_ITERATIONS; sweep++ {
		worstDiff := 0.0

		for _, instruction := range instructions {
			worstDiff = max(worstDiff, instruction.Approximate(*positions, 1.99))
		}

		if worstDiff < 1e-6 {
			settled = true
			break
		}
	}

	if settled {
		return coordinate{int(math.Round((*positions)[target].x)), int(math.Round((*positions)[target].y))}, nil
	}

	return coordinate{}, fmt.Errorf("approximation has not concluded after %d iternations", MAX_ITERATIONS)
}

func loadFromFile(filename string) ([]instruction, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	instructions := []instruction{}
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())

		if line == "" {
			continue
		}

		i, err := parseInstruction(line)
		if err != nil {
			return nil, err
		}
		instructions = append(instructions, i)
	}

	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading the file %q failed: %w", filename, err)
	}

	return instructions, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Expected a filename argument only")
		os.Exit(1)
	}

	filename := os.Args[1]

	instructions, err := loadFromFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	coordinate, err := Solve("SHOVEL", instructions)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}

	coordinateX, err := Solve2("X", instructions)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(4)
	}

	fmt.Printf("Part1 solution: %d,%d\n", coordinate.x, coordinate.y)
	fmt.Printf("Part2 solution: %d,%d\n", coordinateX.x, coordinateX.y)
}
