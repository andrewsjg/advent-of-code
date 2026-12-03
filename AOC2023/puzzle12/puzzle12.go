package puzzle12

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/andrewsjg/AOC2023/utils"
)

func Part1Solve(input string) {
	file, err := os.ReadFile(input)
	if err != nil {
		fmt.Println(err)
	}

	stringInput := string(file)

	scanner := bufio.NewScanner(strings.NewReader(stringInput))

	for scanner.Scan() {
		line := scanner.Text()

		rowCriteria := []int{}
		conditionRecord := ""
		for idx, chr := range line {
			if unicode.IsDigit(chr) {
				rc := line[idx:]
				rowCriteria, err = utils.StringToInt(rc, ",")

				if err != nil {
					fmt.Println(err)
				}

				break
			} else {
				conditionRecord = conditionRecord + string(chr)
			}
		}

		//fmt.Println(conditionRecord)
		//fmt.Println(rowCriteria)

		//fmt.Println(findArrangements(conditionRecord, rowCriteria[0]))

		findArrangements(conditionRecord, rowCriteria)
	}

}

func findArrangements(conditionRecord string, criteria []int) int {

	fmt.Print("Condition Record: ")
	fmt.Println(conditionRecord)
	fmt.Print("Criteria: ")
	fmt.Println(criteria)
	fmt.Println()
   
	return 0
}
