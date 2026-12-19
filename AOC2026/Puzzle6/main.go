package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Corner struct {
	ID int
}

type Edge struct {
	ID int
}

type Boundary struct {
	Corners []Corner
	Edges   []Edge
	Order   []int // Light IDs in boundary order
}

type Coordinate struct {
	X, Y int
}

func readInput(input string) map[int][]int {
	// read the input from the file name passed via the input parameter
	result := make(map[int][]int)
	// open the file
	file, err := os.Open(input)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// parse the line into an integer key and a list of integers
		parts := strings.Split(line, "-")
		if len(parts) != 2 {
			continue
		}
		key, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}
		values := []int{}
		for _, valStr := range strings.Split(parts[1], ",") {
			val, err := strconv.Atoi(strings.TrimSpace(valStr))
			if err != nil {
				panic(err)
			}
			values = append(values, val)
		}
		result[key] = values
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return result
}

// Corners are lights with exactly two connections that are connected to edges.
// Edges are lights with exactly three connections that are connected to other edges or to corners.
// A boundary is formed by connecting corners and edges according to their connections.

func buildBoundary(lights map[int][]int) (Boundary, error) {
	// Build an undirected graph.
	connections := make(map[int]map[int]bool)

	for id, neighbours := range lights {
		if connections[id] == nil {
			connections[id] = make(map[int]bool)
		}

		for _, neighbour := range neighbours {
			if id == neighbour {
				return Boundary{}, fmt.Errorf("light %d connects to itself", id)
			}
			if connections[neighbour] == nil {
				connections[neighbour] = make(map[int]bool)
			}
			connections[id][neighbour] = true
			connections[neighbour][id] = true
		}
	}

	var boundary Boundary
	boundaryLights := make(map[int]bool)

	for id, neighbours := range connections {
		switch len(neighbours) {
		case 2:
			boundary.Corners = append(boundary.Corners, Corner{ID: id})
			boundaryLights[id] = true
		case 3:
			boundary.Edges = append(boundary.Edges, Edge{ID: id})
			boundaryLights[id] = true
		}
	}

	if len(boundary.Corners) == 0 {
		return Boundary{}, fmt.Errorf("no corners found")
	}

	// Each boundary light must connect to exactly two boundary lights.
	for id := range boundaryLights {
		count := 0
		for neighbour := range connections[id] {
			if boundaryLights[neighbour] {
				count++
			}
			if len(connections[id]) == 2 && len(connections[neighbour]) != 3 {
				return Boundary{}, fmt.Errorf("corner %d is not connected to an edge", id)
			}
		}
		if count != 2 {
			return Boundary{}, fmt.Errorf("boundary light %d has %d boundary connections", id, count)
		}
	}

	start := boundary.Corners[0].ID
	current := start
	previous := 0
	hasPrevious := false
	visited := make(map[int]bool)

	for {
		if visited[current] {
			return Boundary{}, fmt.Errorf("boundary revisits light %d", current)
		}
		visited[current] = true
		boundary.Order = append(boundary.Order, current)

		var next int
		for neighbour := range connections[current] {
			if boundaryLights[neighbour] && (!hasPrevious || neighbour != previous) {
				next = neighbour
				break
			}
		}

		if next == start {
			break
		}
		previous, current = current, next
		hasPrevious = true
	}

	if len(visited) != len(boundaryLights) {
		return Boundary{}, fmt.Errorf("boundary contains disconnected loops")
	}

	return boundary, nil
}

func extractCornerIDs(corners []Corner) []int {
	ids := make([]int, len(corners))
	for i, corner := range corners {
		ids[i] = corner.ID
	}
	return ids
}

func extractEdgeIDs(edges []Edge) []int {
	ids := make([]int, len(edges))
	for i, edge := range edges {
		ids[i] = edge.ID
	}
	return ids
}

func stripBoundary(lights map[int][]int, boundary Boundary) map[int][]int {
	removed := make(map[int]bool)
	for _, id := range boundary.Order {
		removed[id] = true
	}

	remaining := make(map[int][]int)

	for id, neighbours := range lights {
		if !removed[id] {
			if _, exists := remaining[id]; !exists {
				remaining[id] = nil
			}
		}

		for _, neighbour := range neighbours {
			if !removed[neighbour] {
				if _, exists := remaining[neighbour]; !exists {
					remaining[neighbour] = nil
				}
			}

			if !removed[id] && !removed[neighbour] {
				remaining[id] = append(remaining[id], neighbour)
			}
		}
	}

	return remaining
}

// gridCoordinates reconstructs a rectangular grid from its connections.
func gridCoordinates(lights map[int][]int) (map[int]Coordinate, error) {
	boundary, err := buildBoundary(lights)
	if err != nil {
		return nil, err
	}

	corners := make(map[int]bool)
	for _, corner := range boundary.Corners {
		corners[corner.ID] = true
	}

	var positions []int
	for i, id := range boundary.Order {
		if corners[id] {
			positions = append(positions, i)
		}
	}

	if len(corners) != 4 || len(positions) != 4 || positions[0] != 0 {
		return nil, fmt.Errorf("expected a rectangular boundary with four corners")
	}

	width := positions[1]
	height := positions[2] - positions[1]
	if width != positions[3]-positions[2] ||
		height != len(boundary.Order)-positions[3] {
		return nil, fmt.Errorf("opposite boundary sides have different lengths")
	}

	// Connections in the input are not necessarily listed in both directions.
	graph := make(map[int]map[int]bool)
	for id, neighbours := range lights {
		if graph[id] == nil {
			graph[id] = make(map[int]bool)
		}
		for _, neighbour := range neighbours {
			if graph[neighbour] == nil {
				graph[neighbour] = make(map[int]bool)
			}
			graph[id][neighbour] = true
			graph[neighbour][id] = true
		}
	}

	distances := func(start int) map[int]int {
		distance := map[int]int{start: 0}
		queue := []int{start}

		for i := 0; i < len(queue); i++ {
			current := queue[i]
			for neighbour := range graph[current] {
				if _, visited := distance[neighbour]; !visited {
					distance[neighbour] = distance[current] + 1
					queue = append(queue, neighbour)
				}
			}
		}
		return distance
	}

	left := distances(boundary.Order[0])
	right := distances(boundary.Order[positions[1]])

	if len(left) != len(graph) || len(right) != len(graph) ||
		len(graph) != (width+1)*(height+1) {
		return nil, fmt.Errorf("lights do not form a complete connected rectangle")
	}

	grid := make(map[int]Coordinate)
	occupied := make(map[Coordinate]bool)

	for id := range graph {
		// left = x+y; right = (width-x)+y.
		numerator := left[id] - right[id] + width
		if numerator%2 != 0 {
			return nil, fmt.Errorf("invalid distances for light %d", id)
		}

		x := numerator / 2
		y := left[id] - x
		position := Coordinate{X: x, Y: y}

		if x < 0 || x > width || y < 0 || y > height || occupied[position] {
			return nil, fmt.Errorf("invalid grid position for light %d", id)
		}

		grid[id] = position
		occupied[position] = true
	}

	// Verify that connections match the reconstructed grid.
	for id, neighbours := range graph {
		p := grid[id]
		expected := 0
		if p.X > 0 {
			expected++
		}
		if p.X < width {
			expected++
		}
		if p.Y > 0 {
			expected++
		}
		if p.Y < height {
			expected++
		}
		if len(neighbours) != expected {
			return nil, fmt.Errorf("unexpected connections for light %d", id)
		}

		for neighbour := range neighbours {
			q := grid[neighbour]
			dx, dy := p.X-q.X, p.Y-q.Y
			if dx < 0 {
				dx = -dx
			}
			if dy < 0 {
				dy = -dy
			}
			if dx+dy != 1 {
				return nil, fmt.Errorf("invalid connection between %d and %d", id, neighbour)
			}
		}
	}

	return grid, nil
}

func transform(p Coordinate, orientation int) Coordinate {
	x, y := p.X, p.Y

	if orientation&1 != 0 {
		x, y = y, x
	}
	if orientation&2 != 0 {
		x = -x
	}
	if orientation&4 != 0 {
		y = -y
	}
	return Coordinate{X: x, Y: y}
}

func orientGrid(grid map[int]Coordinate, anchors map[int]Coordinate) (map[int]Coordinate, error) {

	for id := range anchors {
		if _, ok := grid[id]; !ok {
			return nil, fmt.Errorf("anchor light %d not found", id)
		}
	}

	chosen := -1
	var offset Coordinate

	for orientation := 0; orientation < 8; orientation++ {
		first := transform(grid[1], orientation)
		shift := Coordinate{
			X: anchors[1].X - first.X,
			Y: anchors[1].Y - first.Y,
		}

		matches := true
		for id, expected := range anchors {
			p := transform(grid[id], orientation)
			if p.X+shift.X != expected.X || p.Y+shift.Y != expected.Y {
				matches = false
				break
			}
		}

		if matches {
			if chosen != -1 {
				return nil, fmt.Errorf("anchors do not determine a unique orientation")
			}
			chosen, offset = orientation, shift
		}
	}

	if chosen == -1 {
		return nil, fmt.Errorf("no grid orientation matches all three anchors")
	}

	result := make(map[int]Coordinate, len(grid))
	for id, p := range grid {
		p = transform(p, chosen)
		result[id] = Coordinate{X: p.X + offset.X, Y: p.Y + offset.Y}
	}
	return result, nil
}

func drawBoundary(boundary Boundary) error {
	corners := make(map[int]bool)
	for _, corner := range boundary.Corners {
		corners[corner.ID] = true
	}

	if len(corners) != 4 || len(boundary.Order) == 0 || !corners[boundary.Order[0]] {
		return fmt.Errorf("expected a boundary starting at one of four corners")
	}

	var positions []int
	seen := make(map[int]bool)
	cellWidth := 1

	for i, id := range boundary.Order {
		if seen[id] {
			return fmt.Errorf("boundary repeats light %d", id)
		}
		seen[id] = true

		if corners[id] {
			positions = append(positions, i)
		}
		if width := len(strconv.Itoa(id)); width > cellWidth {
			cellWidth = width
		}
	}

	if len(positions) != 4 {
		return fmt.Errorf("boundary order must contain all four corners")
	}

	width := positions[1]
	height := positions[2] - positions[1]
	if width != positions[3]-positions[2] ||
		height != len(boundary.Order)-positions[3] {
		return fmt.Errorf("opposite boundary sides have different lengths")
	}

	// Print either the top or bottom row.
	printRow := func(bottom bool) {
		for x := 0; x <= width; x++ {
			index := x
			if bottom {
				index = 2*width + height - x
			}
			id := boundary.Order[index]

			if x == width {
				fmt.Println(id)
			} else {
				fmt.Printf("%-*d--", cellWidth, id)
			}
		}
	}

	printRow(false)
	for y := 1; y <= height; y++ {
		fmt.Println("|" + strings.Repeat(" ", (cellWidth+2)*width-1) + "|")

		if y == height {
			printRow(true)
		} else {
			left := boundary.Order[len(boundary.Order)-y]
			right := boundary.Order[width+y]
			gap := (cellWidth+2)*width - cellWidth
			fmt.Printf("%-*d%s%d\n", cellWidth, left, strings.Repeat(" ", gap), right)
		}
	}

	return nil
}

func part1(lights map[int][]int) int {
	for {
		if len(lights) == 0 {
			fmt.Fprintln(os.Stderr, "No single middle light found")
			os.Exit(1)
		}

		if len(lights) == 1 {
			for id := range lights {

				return id
			}

		}

		boundary, err := buildBoundary(lights)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Cannot build next boundary: %v\n", err)
			os.Exit(1)
		}

		lights = stripBoundary(lights, boundary)
	}
}

func main() {

	lights := readInput("input.txt")

	middleLight := part1(stripBoundary(lights, Boundary{}))
	fmt.Printf("Part 1 - Middle light: %d\n", middleLight)

	// Make the grid out of the lights structure.
	grid, err := gridCoordinates(lights)
	if err != nil {
		panic(err)
	}

	anchors := map[int]Coordinate{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	}
	grid, err = orientGrid(grid, anchors)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Part 2 - Light 2026 coordinates: %v\n", grid[2026])

}
