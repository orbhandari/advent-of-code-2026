package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("input")
	if err != nil {
		log.Fatalf("failed to read file %v", err)
	}

	input := strings.Split(string(data), "\n")
	if len(input) <= 0 {
		log.Fatal("input is empty")
	}

	numRows := len(input) - 1
	numCols := len(input[0])

	forest := make([][]string, numRows)

	for rowIdx := range forest {
		forest[rowIdx] = make([]string, numCols)
	}

	for rowIdx, line := range input {
		for colIdx, char := range line {
			forest[rowIdx][colIdx] = string(char)
		}
	}

	partOne(forest, numRows, numCols)
	partTwo(forest, numRows, numCols)
}

func partOne(forest [][]string, numRows, numCols int) {
	// Brute force it!
	numSquares := 0

	for rowIdx, row := range forest {
		for colIdx := range row {
			for width := 1; width <= min(numRows-1-rowIdx, numCols-1-colIdx); width++ {
				isSquare := forest[rowIdx][colIdx] == "#" && forest[rowIdx+width][colIdx] == "#" && forest[rowIdx][colIdx+width] == "#" && forest[rowIdx+width][colIdx+width] == "#"
				if isSquare {
					numSquares++
				}
			}
		}
	}

	fmt.Println("Part one, no. of squares:", numSquares)
}

type Pair struct {
	Y int
	X int
}

func findPartitions(width int) []Pair {
	var partitions []Pair

	for i := range width {
		partitions = append(partitions, Pair{0 + i, width - i})
	}

	return partitions
}

func partTwo(forest [][]string, numRows, numCols int) {
	// Brute force it!
	numSquares := 0

	for rowIdx, row := range forest {
		for colIdx := range row {
			for width := 1; width <= min(numRows-1, numCols-1); width++ {
				parts := findPartitions(width)

				for _, part := range parts {
					pivot := Pair{rowIdx, colIdx}
					topLeft := Pair{rowIdx - part.Y, colIdx + part.X}
					topRight := Pair{topLeft.Y + part.X, topLeft.X + part.Y}
					bottomLeft := Pair{topRight.Y + part.Y, topRight.X - part.X}

					checkBoundsRc := func(p Pair) bool {
						return p.Y >= 0 && p.Y < numRows && p.X >= 0 && p.X < numCols
					}

					if !checkBoundsRc(pivot) || !checkBoundsRc(topLeft) || !checkBoundsRc(topRight) || !checkBoundsRc(bottomLeft) {
						continue
					}

					checkTree := func(p Pair) bool {
						return forest[p.Y][p.X] == "#"
					}

					if checkTree(pivot) && checkTree(topLeft) && checkTree(topRight) && checkTree(bottomLeft) {
						numSquares++
					}
				}
			}
		}
	}

	fmt.Println("Part two, no. of squares:", numSquares)
}
