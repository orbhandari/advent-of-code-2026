package main

import (
	"fmt"
	"log"
	"os"
	"bufio"
	"strconv"
	"cmp"
	"maps"
	"slices"
)

const INPUT_FILE_PATH = "input.txt"
 
func main() {
	var input_file_path string

	if len(os.Args) < 2 {
		fmt.Println("Input file path not passed in. Default path:", INPUT_FILE_PATH)
		input_file_path = INPUT_FILE_PATH
	} else {
		input_file_path = os.Args[1]
	}

	file, err := os.Open(input_file_path) 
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

	//for id, count := range idToCount {
	//	fmt.Printf("%d: %d\n", id, count)
	//}
	
	partOneSortedIds := slices.SortedFunc(maps.Keys(idToCount), func(a, b int) int {
		return cmp.Compare(idToCount[b], idToCount[a])
	})

	partTwoSortedIds := slices.SortedFunc(maps.Keys(idToCount), func(a, b int) int {
		return cmp.Compare(idToCount[a], idToCount[b])
	})
		
	fmt.Println("Solution, part 1:", partOneSortedIds[0] * partOneSortedIds[1] * partOneSortedIds[2])
	fmt.Println("Solution, part 2:", partTwoSortedIds[0] * partTwoSortedIds[1] * partTwoSortedIds[2])
	

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

}

