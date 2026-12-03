package utils

import (
	"os"
	"strconv"
	"strings"
)

func ReadLines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func ToInts(array []string) []int {
	data := make([]int, 0, len(array))

	for _, element := range array {
		element, err := strconv.Atoi(element)
		if err != nil {
			panic("Unable to convert into Int Array")
		}

		data = append(data, element)
	}

	return data
}

func FindIdx[T comparable](array []T, element T) int {
	for idx, e := range array {
		if element == e {
			return idx
		}
	}

	panic("Cannot find index in array")
}

func Sum(array []int) int {
	sum := 0

	for _, element := range array {
		sum += element
	}

	return sum
}
