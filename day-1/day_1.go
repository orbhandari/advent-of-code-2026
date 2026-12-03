package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	inputfilePath := "input.txt"

	if len(os.Args) < 2 {
		fmt.Println("Input file path not passed in. Default path:", inputfilePath)
	} else {
		inputfilePath = os.Args[1]
	}

	file, err := os.Open(inputfilePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	idToCount := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()

		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		idToCount[id] += 1
	}

	partOneSortedIds := slices.SortedFunc(maps.Keys(idToCount), func(a, b int) int {
		return cmp.Compare(idToCount[b], idToCount[a])
	})

	partTwoSortedIds := slices.SortedFunc(maps.Keys(idToCount), func(a, b int) int {
		return cmp.Compare(idToCount[a], idToCount[b])
	})

	fmt.Println("Solution, part 1:", partOneSortedIds[0]*partOneSortedIds[1]*partOneSortedIds[2])
	fmt.Println("Solution, part 2:", partTwoSortedIds[0]*partTwoSortedIds[1]*partTwoSortedIds[2])

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
