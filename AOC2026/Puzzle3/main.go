package main

import (
	"bufio"
	"fmt"
	"os"
)

type treeCoord struct {
	x int
	y int
}

type forest []treeCoord

func readInput(filename string) forest {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		return nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var trees forest
	y := 0
	for scanner.Scan() {
		line := scanner.Text()
		for x, char := range line {
			if char == '#' {
				trees = append(trees, treeCoord{x: x, y: y})
			}
		}
		y++
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
	}
	return trees
}

func findSquares(forest forest) int {

	count := 0
	for _, topLeft := range forest {
		for _, bottomRight := range forest {
			if bottomRight.x > topLeft.x && bottomRight.y > topLeft.y && bottomRight.x-topLeft.x == bottomRight.y-topLeft.y {
				// Figure out where the bottom left and top right corners of the square would be,
				bottomLeft := treeCoord{x: topLeft.x, y: bottomRight.y}
				topRight := treeCoord{x: bottomRight.x, y: topLeft.y}

				// Check if there is a tree at those coordinates, if so, we have found a square.
				if contains(forest, bottomLeft) && contains(forest, topRight) {
					count++
				}

			}
		}
	}
	return count
}

func findRotatedSquares(trees forest) int {
	count := 0

	for i := 0; i < len(trees); i++ {
		for j := i + 1; j < len(trees); j++ {
			tree1, tree2 := trees[i], trees[j]
			dx, dy := tree2.x-tree1.x, tree2.y-tree1.y

			for _, sign := range []int{1, -1} {
				px, py := -dy*sign, dx*sign
				c := treeCoord{x: tree1.x + px, y: tree1.y + py}
				d := treeCoord{x: tree2.x + px, y: tree2.y + py}

				if contains(trees, c) && contains(trees, d) {
					count++
				}
			}
		}
	}

	// Each square is found once for each of its four sides.
	return count / 4
}

// Does the forest contain a tree at the given coordinate?
func contains(forest forest, coord treeCoord) bool {
	for _, c := range forest {
		if c == coord {
			return true
		}
	}
	return false
}

func main() {
	forest := readInput("input.txt")
	squares := findSquares(forest)

	fmt.Printf("Part 1 - Total number of squares in the map: %d\n", squares)

	squares = findRotatedSquares(forest)
	fmt.Printf("Part 2 - Total number of squares in the map: %d\n", squares)

}
