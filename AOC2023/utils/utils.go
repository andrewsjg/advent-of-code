package utils

import (
	"strconv"
	"strings"
)

func StringToInt(input string, separator string) (result []int, err error) {

	inputArray := strings.Split(input, separator)

	for i := 0; i < len(inputArray); i++ {
		num, err := strconv.Atoi(string(inputArray[i]))

		if err != nil {
			return []int{}, err
		}

		result = append(result, num)
	}

	return result, nil
}

func RemoveItem[I comparable](input []I, item I) []I {
	output := []I{}

	for _, inputItem := range input {
		if item != inputItem {
			output = append(output, inputItem)
		}
	}

	return output
}
