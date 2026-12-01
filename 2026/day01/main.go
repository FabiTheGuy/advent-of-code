package main

import (
	"math"
	"os"
	"strconv"
	"strings"
)

func readInts(path string) []int {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	numbers := make([]int, 0, len(lines))

	for _, line := range lines {
		num, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			panic(err)
		}

		numbers = append(numbers, num)
	}

	return numbers
}

func popMax(counts *[]int) int {
	max, maxIdx := math.MinInt, -1

	for idx, count := range *counts {
		if count > max {
			max, maxIdx = count, idx
		}
	}

	(*counts)[maxIdx] = math.MinInt

	return maxIdx
}

func popMin(counts *[]int) int {
	min, minIdx := math.MaxInt32, -1

	for idx, count := range *counts {
		if count < min && count > 0 {
			min, minIdx = count, idx
		}
	}

	(*counts)[minIdx] = math.MaxInt32

	return minIdx
}

func solveTaskOne(nums []int) int {
	counts := make([]int, 1000)

	for _, num := range nums {
		counts[num] = counts[num] + 1
	}

	return popMax(&counts) * popMax(&counts) * popMax(&counts)
}

func solveTaskTwo(nums []int) int {
	counts := make([]int, 1000)

	for _, num := range nums {
		counts[num] = counts[num] + 1
	}

	return popMin(&counts) * popMin(&counts) * popMin(&counts)
}
