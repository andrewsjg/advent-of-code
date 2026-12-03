package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// Read the input into a slice of integers. Even though I can one shot
// this, I'd rather wrangle everything into a structure I can work with easily.

func processInput(inputFile string) []int {
	output := []int{}
	file, err := os.Open(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		return output
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting string to int: %v\n", err)
			os.Exit(1)
		}
		output = append(output, num)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
	}

	return output

}

// Create a map of all of the input numbers with a count of each.
func mapInput(input []int) map[int]int {
	mapped := make(map[int]int)
	for _, num := range input {
		mapped[num] = mapped[num] + 1
	}

	return mapped
}

// Find the top 3 numbers in the map and return them as a slice of integers.
func findTop3(mapped map[int]int) []int {
	top3 := []int{}
	for i := 0; i < 3; i++ {
		maxNum := 0
		maxCount := 0
		for num, count := range mapped {
			if count > maxCount {
				maxNum = num
				maxCount = count
			}
		}
		top3 = append(top3, maxNum)
		delete(mapped, maxNum)
	}

	return top3
}

// Find the bottom 3 numbers in the map and return them as a slice of integers.
func findBottom3(mapped map[int]int) []int {
	bottom3 := []int{}
	for i := 0; i < 3; i++ {
		minNum := 0
		minCount := -1
		for num, count := range mapped {
			if minCount == -1 || count < minCount {
				minNum = num
				minCount = count
			}
		}
		bottom3 = append(bottom3, minNum)
		delete(mapped, minNum)
	}

	return bottom3
}

func main() {

	input := processInput("input.txt")

	fmt.Printf("Part 1\n\n")

	top3 := findTop3(mapInput(input))

	fmt.Println("Top 3 numbers:")
	total := 1
	for _, num := range top3 {
		total = total * num

		fmt.Printf("%d\n", num)
	}
	fmt.Println()
	fmt.Printf("Top 3 Total: %d\n", total)

	fmt.Printf("Part 2\n\n")
	bottom3 := findBottom3(mapInput(input))

	fmt.Println("Bottom 3 numbers:")
	total = 1
	for _, num := range bottom3 {
		total = total * num

		fmt.Printf("%d\n", num)
	}
	fmt.Println()
	fmt.Printf("Bottom 3 Total: %d\n", total)
}
