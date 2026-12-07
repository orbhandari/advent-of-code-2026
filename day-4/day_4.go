package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("input")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	partOne := 0
	var megaBarcode strings.Builder
	for scanner.Scan() {
		line := scanner.Text()
		megaBarcode.WriteString(line)
		partOne += computeMinimumInstructions(line)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part one:", partOne)
	fmt.Println("Part two:", computeMinimumInstructions(megaBarcode.String()))
}

func computeMinimumInstructions(line string) int {
	L := len(line)
	minInstructions := L
	for l := range L {
		ln := l + 1 // Loop from 1 to entire length
		instructions := []rune(line[:ln])

		// Check if the instructions work
		match := true
		for i, targetColor := range line {
			if targetColor != instructions[i%ln] {
				if instructions[i%ln] == '?' && targetColor != '?' {
					instructions[i%ln] = targetColor
				} else if targetColor != '?' {
					match = false
					break
				}
			}
		}

		if match {
			minInstructions = ln
			break
		}
	}

	return minInstructions
}
