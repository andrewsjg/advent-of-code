package main

import (
	"bufio"
	"fmt"
	"os"
)

func part1(input string) int {
	total := 0

	file, err := os.Open(input)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		minLength := countUniqueCharacters(line)
		for i := minLength; i <= len(line); i++ {
			if checkBarcode(line, i) {
				total += i
				break
			}
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return total

}

func part2(input string) int {
	total := 0
	barcode := ""
	file, err := os.Open(input)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		barcode = barcode + line
	}

	minLength := countUniqueCharacters(barcode)
	for i := minLength; i <= len(barcode); i++ {
		if checkBarcode(barcode, i) {
			total += i
			break
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return total

}

func countUniqueCharacters(s string) int {
	unique := make(map[rune]struct{})
	for _, char := range s {
		if char != '?' {
			unique[char] = struct{}{}
		}
	}

	if len(unique) == 0 {
		return 1
	}

	return len(unique)
}

func checkBarcode(barcode string, instructionLength int) bool {
	slots := make([]byte, instructionLength) // 0 means "not decided yet"

	for i := 0; i < len(barcode); i++ {
		c := barcode[i]
		if c == '?' {
			continue
		}
		slot := i % instructionLength
		if slots[slot] == 0 {
			slots[slot] = c // first known letter decides this instruction
		} else if slots[slot] != c {
			return false // two different known letters need the same instruction
		}
	}
	return true
}

func main() {
	fmt.Printf("Part1 - total number of instructions: %d\n", part1("input.txt"))
	fmt.Printf("Part2 - total number of instructions: %d\n", part2("input.txt"))
}
