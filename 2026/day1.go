package aoc2026

import (
	"bufio"
	"sort"
	"strconv"
)

func getMostCommonValue(input []string) string {
	// Implementation for getting the most common value
	mostCommonValue := ""
	mostCommonCount := 0
	valueCount := make(map[string]int)

	for _, value := range input {
		valueCount[value]++
		if valueCount[value] > mostCommonCount {
			mostCommonCount = valueCount[value]
			mostCommonValue = value
		}
	}

	return mostCommonValue
}

func GetThreeMostCommonValues(scanner *bufio.Scanner) []string {
	// Implementation for getting the three most common values
	valueCount := make(map[string]int)
	for scanner.Scan() {
		value := scanner.Text()
		valueCount[value]++
	}

	// Create a slice of key-value pairs to sort
	type kv struct {
		Key   string
		Value int
	}
	var sortedValues []kv
	for k, v := range valueCount {
		sortedValues = append(sortedValues, kv{k, v})
	}

	// Sort the slice based on the count in descending order
	sort.Slice(sortedValues, func(i, j int) bool {
		return sortedValues[i].Value > sortedValues[j].Value
	})

	// Get the top three most common values
	var mostCommon []string
	for i := 0; i < 3 && i < len(sortedValues); i++ {
		mostCommon = append(mostCommon, sortedValues[i].Key)
	}

	return mostCommon
}

func getThreeLeastCommonValues(scanner *bufio.Scanner) []string {
	// Implementation for getting the three least common values
	valueCount := make(map[string]int)
	for scanner.Scan() {
		value := scanner.Text()
		valueCount[value]++
	}

	// Create a slice of key-value pairs to sort
	type kv struct {
		Key   string
		Value int
	}
	var sortedValues []kv
	for k, v := range valueCount {
		sortedValues = append(sortedValues, kv{k, v})
	}

	// Sort the slice based on the count in ascending order
	sort.Slice(sortedValues, func(i, j int) bool {
		return sortedValues[i].Value < sortedValues[j].Value
	})

	// Get the top three least common values
	var leastCommon []string
	for i := 0; i < 3 && i < len(sortedValues); i++ {
		leastCommon = append(leastCommon, sortedValues[i].Key)
	}

	return leastCommon
}

func GetMultiplicationOfThreeMostCommonValues(scanner *bufio.Scanner) int {
	mostCommonValues := GetThreeMostCommonValues(scanner)
	product := 1
	for _, value := range mostCommonValues {
		// Assuming the values are integers in string format
		intValue, err := strconv.Atoi(value)
		if err != nil {
			continue // Skip if conversion fails
		}
		product *= intValue
	}
	return product
}

func GetMultiplicationOfThreeLeastCommonValues(scanner *bufio.Scanner) int {
	leastCommonValues := getThreeLeastCommonValues(scanner)
	product := 1
	for _, value := range leastCommonValues {
		// Assuming the values are integers in string format
		intValue, err := strconv.Atoi(value)
		if err != nil {
			continue // Skip if conversion fails
		}
		product *= intValue
	}
	return product
}
