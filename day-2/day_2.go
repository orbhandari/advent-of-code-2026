package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const (
	pattern    string = "roygbv"
	patternLen int    = len(pattern)
)

var letterToIndex = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	path := "input"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("read %q: %v", path, err)
	}

	line := strings.TrimSpace(string(data))
	if line == "" {
		log.Fatal("input is empty")
	}

	partOne(line)
	partTwo(line)
}

func distance(startLetter, endLetter rune) int {
	startIndex := letterToIndex[startLetter]
	endIndex := letterToIndex[endLetter]

	if endIndex > startIndex {
		return endIndex - startIndex
	} else {
		return patternLen - startIndex + endIndex
	}
}

func partOne(s string) {
	currentLetter := 'r'
	distanceTravelled := 0
	for _, char := range s {
		distanceTravelled += distance(currentLetter, char)
		currentLetter = char
	}

	fmt.Println("Part one solution:", distanceTravelled)
}

func partTwo(s string) {
	patternRev := "rvbgyo"
	var counts [patternLen]int

	for _, char := range s {
		index := strings.Index(patternRev, string(char))
		counts[index] += 1
	}

	distanceTravelled := 0
	lastTravelled := 'r'

	for index, count := range counts {
		if count > 0 {
			currentLetter := rune(patternRev[index])

			dist := distance(lastTravelled, currentLetter)
			distanceTravelled += dist

			lastTravelled = currentLetter

			// Contribution by consecutive letters (max jump)
			distanceTravelled += (count - 1) * patternLen
		}
	}

	fmt.Println("Part two solution:", distanceTravelled)
}
