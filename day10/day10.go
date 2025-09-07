package day10

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func NewSolver() day2day.Day {
	return Day10{}
}

type Day10 struct {
}

func (d Day10) ParseAndSolve(fileName string, part string) (string, error) {
	// Implement the logic to read and parse the input file
	grid, err := parseInput(fileName)
	if err != nil {
		fmt.Println("Error reading input file: %v\n", err)
		return "", err
	}
	if strings.HasSuffix(fileName, "test.txt") {
		fmt.Println("Parsed input:", grid)
	}
	if part == "part1" {
		sum := solvePart1(grid)
		return fmt.Sprint(sum), nil
	}
	if part == "part2" {

		start := time.Now()
		sum := solvePart2(grid)
		elapsed := time.Since(start)
		fmt.Printf("Execution time for solvePart2: %s\n", elapsed)
		return fmt.Sprint(sum), nil
	}
	return "", fmt.Errorf("invalid part specified: %s", part)
}

func parseInput(fileName string) ([][]int, error) {
	fmt.Println("flow reached parseInput")
	// Implement the logic to read and parse the input file
	byteInput, err := os.ReadFile(fileName)
	//convert byteInput to []string
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		return nil, err
	}

	stringInput := string(byteInput)
	if len(stringInput) == 0 {
		return nil, fmt.Errorf("input file is empty")
	}
	rows := strings.Split(stringInput, "\n")
	grid := make([][]int, len(rows))

	for i, row := range rows {
		grid[i] = make([]int, len(row))
		fmt.Println("rjow is ", row)
		for j, _ := range row {
			grid[i][j], err = strconv.Atoi(string(row[j]))
			if err != nil {
				return nil, fmt.Errorf("error parsing value: %v", err)
			}
		}

	}

	return grid, nil
}

var hasAlreadyTraversedMemo map[string]bool

func solvePart1(grid [][]int) (scoreSum int64) {
	for i := range len(grid) {
		for j := range len(grid[0]) {
			if grid[i][j] == 0 {
				hasAlreadyTraversedMemo = make(map[string]bool)
				score := int64(getScore(i, j, 0, grid))
				scoreSum += score
				// fmt.Printf("score at index %d, %d is %d\n", i, j, score)
			}
		}
	}
	return
}

func getScore(i, j, curVal int, grid [][]int) (score int) {

	if hasAlreadyTraversed, _ := hasAlreadyTraversedMemo[fmt.Sprintf("%d,%d", i, j)]; hasAlreadyTraversed {
		return 0
	} else {
		hasAlreadyTraversedMemo[fmt.Sprintf("%d,%d", i, j)] = true
	}
	if curVal == 9 {
		return 1
	}
	directions := [][]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	rowLen, colLen := len(grid), len(grid[0])

	for _, direction := range directions {
		nextI, nextJ := i+direction[0], j+direction[1]
		if nextI < 0 || nextI >= rowLen || nextJ < 0 || nextJ >= colLen || grid[nextI][nextJ] != curVal+1 {
			continue
		}
		score += getScore(nextI, nextJ, curVal+1, grid)
	}
	return score
}

var ratingMemo map[string]int

func solvePart2(grid [][]int) (ratingsSum int64) {
	ratingMemo = make(map[string]int)
	for i := range len(grid) {
		for j := range len(grid[0]) {
			if grid[i][j] == 0 {

				rating := int64(getTrailRatings(i, j, 0, grid))
				ratingsSum += rating
				// main.Logger. ("score at index %d, %d is %d\n", i, j, score)
				// main.Logger.
			}
		}
	}
	return
}

func getTrailRatings(i, j, curVal int, grid [][]int) (rating int) {
	if curVal == 9 {
		return 1
	}
	if rating, exists := ratingMemo[fmt.Sprintf("%d,%d", i, j)]; exists {
		return rating
	}
	directions := [][]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	rowLen, colLen := len(grid), len(grid[0])

	for _, direction := range directions {
		nextI, nextJ := i+direction[0], j+direction[1]
		if nextI < 0 || nextI >= rowLen || nextJ < 0 || nextJ >= colLen || grid[nextI][nextJ] != curVal+1 {
			continue
		}
		rating += getTrailRatings(nextI, nextJ, curVal+1, grid)
	}
	ratingMemo[fmt.Sprintf("%d,%d", i, j)] = rating
	return rating
}
