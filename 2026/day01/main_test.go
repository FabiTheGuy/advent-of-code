package main

import "testing"

func TestDay01Task1Small(t *testing.T) {
	result := solveTaskOne(readInts("small.txt"))
	solution := 186276
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
}

func TestDay01Task1Large(t *testing.T) {
	result := solveTaskOne(readInts("large.txt"))
	solution := 122120325
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
}

func TestDay01Task2Small(t *testing.T) {
	result := solveTaskTwo(readInts("small.txt"))
	solution := 193050
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
}

func TestDay01Task2Large(t *testing.T) {
	result := solveTaskTwo(readInts("large.txt"))
	solution := 134809948
	if result != solution {
		t.Errorf("Wrong solution: result=%d != solution=%d", result, solution)
	}
}
