package day8

import (
	"AOC_2024/day2day"
	"fmt"
	"math"
	"os"
	"strings"
	"time"
)

func NewSolver() day2day.Day {
	return Day8{}
}

type Day8 struct {
}

func (d Day8) ParseAndSolve(fileName string, part string) (string, error) {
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

func parseInput(fileName string) ([][]rune, error) {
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
	grid := make([][]rune, len(rows))

	for i, row := range rows {
		// fmt.Println("row is ", row)
		grid[i] = []rune(row)
	}

	return grid, nil
}

func solvePart1(grid [][]rune) (count int) {
	//create hashmap locations for each tower type
	hasAntiNode := make([][]bool, len(grid))
	for i := range hasAntiNode {
		hasAntiNode[i] = make([]bool, len(grid[0]))
	}
	towerSymbolLocationsMap := trackTowers(grid)
	fmt.Println(towerSymbolLocationsMap)
	for _, locations := range towerSymbolLocationsMap {
		for i := 0; i < len(locations)-1; i++ {
			for j := i + 1; j < len(locations); j++ {
				findAndMarkAntiNodes(grid, locations[i], locations[j], hasAntiNode)
			}
		}
	}
	for i, hasAntiNodeRow := range hasAntiNode {
		for j, _ := range hasAntiNodeRow {
			if hasAntiNode[i][j] {
				count++
			}
		}
	}
	return count
}

func trackTowers(grid [][]rune) map[rune][][]int {
	towerSymbolLocationsMap := make(map[rune][][]int)
	for i, row := range grid {
		for j, symbol := range row {
			if symbol != '.' {
				if towerSymbolLocationsMap[symbol] == nil {
					towerSymbolLocationsMap[symbol] = make([][]int, 0)
				}
				towerSymbolLocationsMap[symbol] = append(towerSymbolLocationsMap[symbol], []int{i, j})
			}
		}
	}
	return towerSymbolLocationsMap
}

func findAndMarkAntiNodes(grid [][]rune, location1 []int, location2 []int, hasAntiNode [][]bool) {
	slopeY, slopeX := location2[1]-location1[1], location2[0]-location1[0]
	rowLen, colLen := len(grid), len(grid[0])
	// go fwd (atleast I think it is fwd if location 2 is greater in x and y than location1)
	for curX, curY := location1[0], location1[1]; curX >= 0 && curX < rowLen && curY >= 0 && curY < colLen; curX, curY = curX+slopeX, curY+slopeY {
		distFromTower1 := math.Abs(float64(location1[0])-float64(curX)) + math.Abs(float64(location1[1])-float64(curY))
		distFromTower2 := math.Abs(float64(location2[0])-float64(curX)) + math.Abs(float64(location2[1])-float64(curY))
		if (distFromTower1 != 0 && distFromTower2 != 0) && (2*distFromTower1 == distFromTower2 || distFromTower1 == 2*distFromTower2) {
			if !hasAntiNode[curX][curY] {
				hasAntiNode[curX][curY] = true
			}
		}
	}

	slopeY, slopeX = slopeY*-1, slopeX*-1
	for curX, curY := location1[0], location1[1]; curX >= 0 && curX < rowLen && curY >= 0 && curY < colLen; curX, curY = curX+slopeX, curY+slopeY {
		distFromTower1 := int(math.Abs(float64(location1[0])-float64(curX)) + math.Abs(float64(location1[1])-float64(curY)))
		distFromTower2 := int(math.Abs(float64(location2[0])-float64(curX)) + math.Abs(float64(location2[1])-float64(curY)))
		// fmt.Println(location1, location2, curX, curY, distFromTower1, distFromTower2)
		if (distFromTower1 != 0 && distFromTower2 != 0) && (2*distFromTower1 == distFromTower2 || distFromTower1 == 2*distFromTower2) {
			if !hasAntiNode[curX][curY] {
				hasAntiNode[curX][curY] = true
			}
		}
	}
}

func solvePart2(grid [][]rune) (count int) {
	//create hashmap locations for each tower type
	hasAntiNode := make([][]bool, len(grid))
	for i := range hasAntiNode {
		hasAntiNode[i] = make([]bool, len(grid[0]))
	}
	towerSymbolLocationsMap := trackTowers(grid)
	fmt.Println(towerSymbolLocationsMap)
	for _, locations := range towerSymbolLocationsMap {
		for i := 0; i < len(locations)-1; i++ {
			for j := i + 1; j < len(locations); j++ {
				findAndMarkEasyAntiNodes(grid, locations[i], locations[j], hasAntiNode)
			}
		}
	}
	for i, hasAntiNodeRow := range hasAntiNode {
		for j, _ := range hasAntiNodeRow {
			if hasAntiNode[i][j] {
				count++
			}
		}
	}
	return count
}

func findAndMarkEasyAntiNodes(grid [][]rune, location1 []int, location2 []int, hasAntiNode [][]bool) {
	slopeY, slopeX := location2[1]-location1[1], location2[0]-location1[0]
	rowLen, colLen := len(grid), len(grid[0])
	// go fwd (atleast I think it is fwd if location 2 is greater in x and y than location1)
	for curX, curY := location1[0], location1[1]; curX >= 0 && curX < rowLen && curY >= 0 && curY < colLen; curX, curY = curX+slopeX, curY+slopeY {
		hasAntiNode[curX][curY] = true
	}

	slopeY, slopeX = slopeY*-1, slopeX*-1
	for curX, curY := location1[0], location1[1]; curX >= 0 && curX < rowLen && curY >= 0 && curY < colLen; curX, curY = curX+slopeX, curY+slopeY {
		hasAntiNode[curX][curY] = true
	}
}
