package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func readInput(input string) []string {
	components := []string{}
	file, err := os.Open(input)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// split the line into individual components, each component is the thing that is inside the square brackets

		start := -1
		for i, char := range line {
			if char == '[' {
				start = i + 1
			} else if char == ']' && start != -1 {
				components = append(components, line[start:i])
				start = -1
			}
		}

	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return components
}

func doOp(op string, currentValue int) int {

	//fmt.Printf("Applying operation: %s to current value: %d\n", op, currentValue)
	returnVal := currentValue
	// parse the operation and apply it to the current value
	if val, err := strconv.Atoi(op); err == nil {
		// append val to the current value
		strVal := strconv.Itoa(currentValue) + strconv.Itoa(val)
		returnVal, err = strconv.Atoi(strVal)
		if err != nil {
			panic(err)
		}

		return returnVal
	}

	// If the first chaaracter of the op is '*', multiply the current value by the number following '*'
	if len(op) > 0 && op[0] == '*' {
		if val, err := strconv.Atoi(op[1:]); err == nil {
			returnVal *= val
		} else {
			panic(err)
		}
		return returnVal
	}

	// If the first chaaracter of the op is '/', divide the current value by the number following '/'
	if len(op) > 0 && op[0] == '/' {
		if val, err := strconv.Atoi(op[1:]); err == nil {
			returnVal /= val
		} else {
			panic(err)
		}
		return returnVal
	}

	// if the operation is 'oct'  change the current value to its octal representation
	if op == "oct" {
		strVal := strconv.FormatInt(int64(currentValue), 8)
		returnVal, err := strconv.Atoi(strVal)
		if err != nil {
			panic(err)
		}
		return returnVal
	}

	// if the operation is 'bksp' remove the last digit from the current value
	if op == "bksp" {
		strVal := strconv.Itoa(currentValue)
		if len(strVal) > 0 {
			strVal = strVal[:len(strVal)-1]
		}
		if strVal == "" {
			strVal = "0"
		}

		returnVal, err := strconv.Atoi(strVal)
		if err != nil {
			panic(err)
		}
		return returnVal
	}

	// if the operation is of the for X->Y then replace all instances of X with Y in the current value
	if len(op) == 4 && op[1:3] == "->" {
		oldChar := op[0]
		newChar := op[3]
		strVal := strconv.Itoa(currentValue)
		strVal = strings.ReplaceAll(strVal, string(oldChar), string(newChar))
		returnVal, err := strconv.Atoi(strVal)
		if err != nil {
			panic(err)
		}
		return returnVal
	}

	return returnVal
}

func part1(instructions []string) int {

	values := make(map[int]struct{})
	for i := 0; i < len(instructions); i++ {
		for j := 0; j < len(instructions); j++ {
			for k := 0; k < len(instructions); k++ {
				currentValue := 0
				currentValue = doOp(instructions[i], currentValue)
				currentValue = doOp(instructions[j], currentValue)
				currentValue = doOp(instructions[k], currentValue)
				values[currentValue] = struct{}{}
			}
		}
	}

	total := 0
	for val := range values {
		total += val
	}

	return total
}

func part2(instructions []string) int {
	values := make(map[int]struct{})
	frontierSet := make(map[int]struct{})

	for i := 0; i < len(instructions); i++ {
		// Level 1 of the search
		currentValue := 0
		frontierSet = make(map[int]struct{})

		currentValue = doOp(instructions[i], currentValue)

		if len(strconv.Itoa(currentValue)) <= 4 {

			// if the value isn't already in the values set then add it to the frontier set
			if _, exists := values[currentValue]; !exists {
				frontierSet[currentValue] = struct{}{}
				values[currentValue] = struct{}{}
			}
		}

		// Iterative depth-first search until the frontier set is empty.
		for len(frontierSet) > 0 {
			newFrontierSet := make(map[int]struct{})
			for val := range frontierSet {
				for j := 0; j < len(instructions); j++ {
					newVal := doOp(instructions[j], val)
					if len(strconv.Itoa(newVal)) <= 4 {
						if _, exists := values[newVal]; !exists {
							newFrontierSet[newVal] = struct{}{}
							values[newVal] = struct{}{}
						}
					}
				}
			}
			frontierSet = newFrontierSet
		}

	}

	total := 0
	for val := range values {
		total += val
	}

	return total
}

func main() {
	instructions := readInput("input.txt")
	total := part1(instructions)
	fmt.Printf("Part 1 - Total: %d\n", total)
	total = part2(instructions)
	fmt.Printf("Part 2 - Total: %d\n", total)

}
