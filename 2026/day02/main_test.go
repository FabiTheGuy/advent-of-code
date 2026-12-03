package main

import (
	"testing"

	"github.com/FabiTheGuy/advent-of-code/2026/utils"
)

var dataLarge = utils.ReadLines("large.txt")

func TestDay02Task1Small(t *testing.T) {
	result := solveTaskOne("roygbv")
	solution := 11
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
	result = solveTaskOne("vbgyor")
	solution = 30
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
	result = solveTaskOne("vvvvvv")
	solution = 35
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
}

func TestDay02Task1Large(t *testing.T) {
	result := solveTaskOne(dataLarge[0])
	solution := 3270
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
}

func TestDay02Task2Small(t *testing.T) {
	result := solveTaskOne(solveTaskTwo("vrvbvg"))
	solution := 33
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
	result = solveTaskOne(solveTaskTwo("groovyyoyo"))
	solution = 55
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
	result = solveTaskOne(solveTaskTwo("roygbvroygbvroygbv"))
	solution = 103
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
}

func TestDay02Task2Large(t *testing.T) {
	schedule := solveTaskTwo(dataLarge[0])
	result := solveTaskOne(schedule)
	solution := 5431
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
}
