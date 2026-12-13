package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type kv struct {
	key string
	val int
}

func mapValuesToSlice(freqMap map[string]kv) []kv {
	var pairs []kv

	for _, v := range freqMap {
		pairs = append(pairs, v)
	}

	return pairs
}

func getResult(pairs []kv) int {
	val1, err := strconv.Atoi(pairs[0].key)
	if err != nil {
		panic(err)
	}
	val2, err := strconv.Atoi(pairs[1].key)
	if err != nil {
		panic(err)
	}
	val3, err := strconv.Atoi(pairs[2].key)
	if err != nil {
		panic(err)
	}

	return val1 * val2 * val3
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	ids := strings.Split(string(input), "\n")
	freqMap := make(map[string]kv)

	for _, id := range ids {
		if _, ok := freqMap[id]; !ok {
			freqMap[id] = kv{id, 0}
		}
		freq := freqMap[id]
		freq.val++
		freqMap[id] = freq
	}

	pairs := mapValuesToSlice(freqMap)
	slices.SortFunc(pairs, func(a, b kv) int {
		return b.val - a.val
	})

	fmt.Println("Part 1: ", getResult(pairs))

	slices.Reverse(pairs)
	fmt.Println("Part 2: ", getResult(pairs))
}
