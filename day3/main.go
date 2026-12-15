package main

import (
	"fmt"
	"os"
)

type pos struct {
	row, col int
}

func formsSquare(p1, p2 pos, posSet map[pos]struct{}) bool {
	if !(p1.row < p2.row && p1.col < p2.col && p1.row-p1.col == p2.row-p2.col) {
		return false
	}

	p3 := pos{p1.row, p2.col}
	p4 := pos{p2.row, p1.col}

	if _, ok := posSet[p3]; !ok {
		return false
	}
	if _, ok := posSet[p4]; !ok {
		return false
	}

	return true
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	// A way to navigate without using extra memory
	row, col := 0, 0
	posSet := make(map[pos]struct{})
	var positions []pos
	for _, char := range input {
		if char == '\n' {
			row++
			col = 0
			continue
		}
		if char == '#' {
			positions = append(positions, pos{row, col})
			posSet[pos{row, col}] = struct{}{}
		}
		col++
	}

	totalSquares := 0
	for i := 0; i < len(positions); i++ {
		for j := i + 1; j < len(positions); j++ {
			if formsSquare(positions[i], positions[j], posSet) {
				totalSquares++
			}
		}
	}

	fmt.Println("Part 1: ", totalSquares)
}
