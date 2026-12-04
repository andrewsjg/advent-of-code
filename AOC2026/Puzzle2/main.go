package main

import (
	"bufio"
	"fmt"
	"os"
)

//red (r), orange (o), yellow (y), green (g), blue (b
// roygb

func readInput(filename string) string {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		return line
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
	}
	return ""
}

func colourIndex(colour rune, colours []rune) (int, bool) {
	for i, c := range colours {
		if c == colour {
			return i, true
		}
	}
	return 0, false
}

func getNextColour(current rune, colours []rune) rune {
	i, ok := colourIndex(current, colours)
	if !ok {
		return 0
	}
	return colours[(i+1)%len(colours)]
}

func getDistance(start, dest rune, colours []rune) (int, bool) {

	distance := 0
	startIndex, ok := colourIndex(start, colours)
	if !ok {
		return 0, false
	}
	destIndex, ok := colourIndex(dest, colours)
	if !ok {
		return 0, false
	}
	distance = (destIndex - startIndex + len(colours)) % len(colours)
	if startIndex == destIndex {
		distance = len(colours)
	}

	return distance, true
}

func runProgramPart1(input string, colours []rune) int {
	totalDistance := 0
	start := 'r'

	for _, char := range input {
		distance, ok := getDistance(start, char, colours)

		if !ok {
			fmt.Fprintf(os.Stderr, "Error: invalid colour %c\n", char)
			os.Exit(1)
		}
		totalDistance += distance
		start = char
	}

	return totalDistance
}

func runProgramPart2(input string, colours []rune) int {
	totalDistance := 0
	start := 'r'

	for len(input) > 0 {
		maxDistance := -1
		var nextChar rune
		var nextIndex int

		for i, char := range input {
			distance, ok := getDistance(start, char, colours)
			if !ok {
				fmt.Fprintf(os.Stderr, "Error: invalid colour %c\n", char)
				os.Exit(1)
			}
			if distance > maxDistance {
				maxDistance = distance
				nextChar = char
				nextIndex = i
			}
		}

		totalDistance += maxDistance
		start = nextChar
		input = input[:nextIndex] + input[nextIndex+1:]
	}

	return totalDistance
}

func main() {
	input := readInput("input.txt")
	colours := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	totalDistance := runProgramPart1(input, colours)
	fmt.Printf("Part 1 - Total distance: %d\n", totalDistance)

	totalDistance = runProgramPart2(input, colours)
	fmt.Printf("Part 2 - Total distance: %d\n", totalDistance)
}
