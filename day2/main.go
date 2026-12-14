package main

import (
	"fmt"
	"os"
)

func part1(indexMap map[rune]int, distMatrix [6][6]int, program string) {
	totalDistance := 0
	currPos := 'r'

	for _, waypoint := range program {
		totalDistance += distMatrix[indexMap[currPos]][indexMap[waypoint]]
		currPos = waypoint
	}

	fmt.Println("Part 1: ", totalDistance)
}

func part2(indexMap map[rune]int, distMatrix [6][6]int, program string) {
	/*
		For max count, you would prefer this order: reverse of roygbv but r -> rvbgyo
		Take the count of all chars
		Then count in between same waypoint distances and prev waypoint checkpoints
		Note: robot starts at 'r' and then follows the program
	*/

	freqMap := make(map[rune]int)
	for _, waypoint := range program {
		freqMap[waypoint]++
	}

	maxDistance := 0
	prevWaypoint := 'r'

	for _, waypoint := range []rune{'r', 'v', 'b', 'g', 'y', 'o'} {
		if freq, ok := freqMap[waypoint]; ok {
			if freq > 1 {
				maxDistance += (freq - 1) * 6
			}
			maxDistance += distMatrix[indexMap[prevWaypoint]][indexMap[waypoint]]
			prevWaypoint = waypoint
		}
	}

	fmt.Println("Part 2: ", maxDistance)
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	program := string(input)
	indexMap := map[rune]int{
		'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5,
	}
	distMatrix := [6][6]int{
		{6, 1, 2, 3, 4, 5},
		{5, 6, 1, 2, 3, 4},
		{4, 5, 6, 1, 2, 3},
		{3, 4, 5, 6, 1, 2},
		{2, 3, 4, 5, 6, 1},
		{1, 2, 3, 4, 5, 6},
	}

	part1(indexMap, distMatrix, program)
	part2(indexMap, distMatrix, program)
}
