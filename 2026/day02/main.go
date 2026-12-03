package main

import (
	"github.com/FabiTheGuy/advent-of-code/2026/utils"
)

var base = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func solveTaskOne(instructions string) int {
	position := 0
	distance := 0

	for _, target := range instructions {
		target_pos := utils.FindIdx(base, target)
		distance += calcDistance(position, target_pos)
		position = target_pos
	}

	return distance
}

func calcDistance(start int, target int) int {
	if target <= start {
		return 6 - start + target
	} else {
		return target - start
	}
}

func solveTaskTwo(instructions string) string {
	occurences := countOccurences(instructions)
	schedule := make([]rune, 0, utils.Sum(occurences))

	for range occurences[0] {
		schedule = append(schedule, base[0])
	}

	for idx := 5; idx >= 1; idx-- {
		if occurences[idx] == 0 {
			continue
		}

		for range occurences[idx] {
			schedule = append(schedule, base[idx])
		}
	}

	return string(schedule)
}

func countOccurences(instructions string) []int {
	occurences := make([]int, 6)

	for _, instruction := range instructions {
		occurences[utils.FindIdx(base, instruction)]++
	}

	return occurences
}
