package day12

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"strings"
	"time"
)

func NewSolver() day2day.Day {
	return Day12{}
}

type Day12 struct {
}

func (d Day12) ParseAndSolve(fileName string, part string) (string, error) {
	// Implement the logic to read and parse the input file
	input, err := parseInput(fileName)
	if err != nil {
		fmt.Println("Error reading input file: %v\n", err)
		return "", err
	}
	if strings.HasSuffix(fileName, "test.txt") {
		fmt.Println("Parsed input:", input)
	}
	if part == "part1" {
		sum := solvePart1(input)
		return fmt.Sprint(sum), nil
	}
	if part == "part2" {

		start := time.Now()
		sum := solvePart2(input)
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
		grid[i] = []rune(row)
	}

	return grid, nil
}

func solvePart1(grid [][]rune) (cost int) {
	visitedAreas := make([][]bool, len(grid))
	for i := range len(grid[0]) {
		visitedAreas[i] = make([]bool, len(grid[0]))
	}
	rowLen, colLen := len(grid), len(grid[0])
	for i := range rowLen {
		for j := range colLen {
			if !visitedAreas[i][j] {
				markedArea, area := floodFill(grid, i, j)
				updateVisitedArea(visitedAreas, markedArea)
				perimeter, _ := shrinkWrapAreaToFindPerimeter(markedArea)
				// exactPerimeter := tracePerimeter(approxPerimeter, i, j)
				fmt.Printf("region: %c, area:%d, perimeter :%d \n", grid[i][j], area, perimeter)
				cost += area * perimeter
			}
		}
	}
	return
}

func solvePart2(grid [][]rune) (cost int) {
	visitedAreas := make([][]bool, len(grid))
	for i := range len(grid[0]) {
		visitedAreas[i] = make([]bool, len(grid[0]))
	}
	rowLen, colLen := len(grid), len(grid[0])
	for i := range rowLen {
		for j := range colLen {
			if !visitedAreas[i][j] {
				markedArea, area := floodFill(grid, i, j)
				updateVisitedArea(visitedAreas, markedArea)
				_, perimeterMap := shrinkWrapAreaToFindPerimeter(markedArea)
				sides := shrinkWrapPerimeterToFindSides(perimeterMap)
				// exactPerimeter := tracePerimeter(approxPerimeter, i, j)
				// fmt.Println(perimeterMap)
				fmt.Printf("region: %c, area:%d, perimeter :%d \n", grid[i][j], area, sides)
				cost += area * sides
				// return
			}
		}
	}
	return
}

func updateVisitedArea(visitedAreas, markedArea [][]bool) {
	rowLen, colLen := len(visitedAreas), len(visitedAreas[0])
	for i := range rowLen {
		for j := range colLen {
			visitedAreas[i][j] = visitedAreas[i][j] || markedArea[i][j]
		}
	}
}

// func solvePart2(input []int) int {

// }

func markPerimeter(markedArea [][]bool, startX, startY int) (perimeter [][]int) {
	// left, right, top, bottom
	perimeterValues := []int{1, 2, 4, 8}
	searchSpace := [][]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	rows, cols := len(markedArea), len(markedArea[0])
	perimeter = make([][]int, rows)
	for i := range rows {
		perimeter[i] = make([]int, cols)
	}
	for i := startX; i < rows; i++ {
		isOutOfArea := true
		for j := startY; j < cols; j++ {

			if markedArea[i][j] {
				isOutOfArea = false
				for k, _ := range searchSpace {
					nextX, nextY := i+searchSpace[k][0], j+searchSpace[k][1]
					if nextX < 0 || nextY < 0 || nextX >= rows || nextY >= cols || !markedArea[nextX][nextY] {
						perimeter[i][j] |= perimeterValues[k]
					}
				}
			}
		}
		if isOutOfArea {
			break
		}
	}
	fmt.Println("Permieter")
	fmt.Println(perimeter)
	fmt.Println("+-------------------------")
	return
}

func floodFill(grid [][]rune, rowPos, colPos int) (markedArea [][]bool, area int) {
	markedArea = make([][]bool, len(grid))
	for i := range len(grid) {
		markedArea[i] = make([]bool, len(grid[0]))
	}

	searchSpace := [][]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

	searchChar := grid[rowPos][colPos]
	q := make([][]int, 0)
	q = append(q, []int{rowPos, colPos})
	markedArea[rowPos][colPos] = true
	for len(q) > 0 {
		coordinate := q[0]
		q = q[1:]
		xPos, yPos := coordinate[0], coordinate[1]

		area++
		for _, searchPos := range searchSpace {
			newXPos, newYPos := xPos+searchPos[0], yPos+searchPos[1]
			if newXPos < 0 || newYPos < 0 || newXPos >= len(grid) || newYPos >= len(grid[0]) || grid[newXPos][newYPos] != searchChar || markedArea[newXPos][newYPos] {
				continue
			}
			markedArea[newXPos][newYPos] = true
			q = append(q, []int{newXPos, newYPos})
		}
	}
	// fmt.Println(rowPos, colPos)
	// fmt.Println(markedArea)
	return
}

func shrinkWrapPerimeterToFindSides(perimeterMap [][]int) (sideCount int) {
	rows, cols := len(perimeterMap), len(perimeterMap[0])
	//  _______
	// |   _   |
	// |  | |  |
	// |__| |__|
	// consider the above edge case while going from left to right
	// we hit the left edge then there is a gap and then there is another left edge
	// to solve this corner case, I had to use hasStarted and hasGap
	// the first edge we encounter when we havent started is correct, then we ecnounter some gap(meaning other character in between) and if we again
	// encounter a left edge consider that to be a boundary as well.
	leftVal, rightVal, topVal, bottomVal := 1, 2, 4, 8
	// left to right
	hasStarted, hasGap := false, false
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if ((perimeterMap[i][j] & topVal) == topVal) && (!hasStarted || (hasStarted && hasGap)) {
				// fmt.Println(i, j, perimeterMap[i][j], perimeterMap[i][j]|topVal)
				sideCount++
				if !hasStarted {
					hasStarted = true
				}

				if hasStarted {
					hasGap = false
				}
			}

			if hasStarted && perimeterMap[i][j]&topVal != topVal {
				hasGap = true
			}
		}
	}

	// right to left
	hasStarted, hasGap = false, false
	for i := 0; i < rows; i++ {
		for j := cols - 1; j >= 0; j-- {
			if ((perimeterMap[i][j] & bottomVal) == bottomVal) && (!hasStarted || (hasStarted && hasGap)) {
				// fmt.Println(i, j, perimeterMap[i][j], perimeterMap[i][j]|topVal)
				sideCount++
				if !hasStarted {
					hasStarted = true
				}

				if hasStarted {
					hasGap = false
				}
			}

			if hasStarted && perimeterMap[i][j]&bottomVal != bottomVal {
				hasGap = true
			}
		}
	}

	// top to bottom
	hasStarted, hasGap = false, false
	for j := 0; j < cols; j++ {
		for i := 0; i < rows; i++ {
			if ((perimeterMap[i][j] & rightVal) == rightVal) && (!hasStarted || (hasStarted && hasGap)) {
				// fmt.Println(i, j, perimeterMap[i][j], perimeterMap[i][j]|topVal)
				sideCount++
				if !hasStarted {
					hasStarted = true
				}

				if hasStarted {
					hasGap = false
				}
			}

			if hasStarted && perimeterMap[i][j]&rightVal != rightVal {
				hasGap = true
			}
		}
	}

	// bottom  to top
	hasStarted, hasGap = false, false
	for j := 0; j < cols; j++ {
		for i := rows - 1; i >= 0; i-- {
			if ((perimeterMap[i][j] & leftVal) == leftVal) && (!hasStarted || (hasStarted && hasGap)) {
				// fmt.Println(i, j, perimeterMap[i][j], perimeterMap[i][j]|topVal)
				sideCount++
				if !hasStarted {
					hasStarted = true
				}

				if hasStarted {
					hasGap = false
				}
			}

			if hasStarted && perimeterMap[i][j]&leftVal != leftVal {
				hasGap = true
			}
		}
	}
	return
}

func shrinkWrapAreaToFindPerimeter(markedArea [][]bool) (perimeter int, perimeterMap [][]int) {
	rows, cols := len(markedArea), len(markedArea[0])

	perimeterMap = make([][]int, rows)
	for i := range rows {
		perimeterMap[i] = make([]int, cols)
	}

	//  _______
	// |   _   |
	// |  | |  |
	// |__| |__|
	// consider the above edge case while going from left to right
	// we hit the left edge then there is a gap and then there is another left edge
	// to solve this corner case, I had to use hasStarted and hasGap
	// the first edge we encounter when we havent started is correct, then we ecnounter some gap(meaning other character in between) and if we again
	// encounter a left edge consider that to be a boundary as well.

	// left to right
	hasStarted, hasGap := false, false
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if markedArea[i][j] && (!hasStarted || hasStarted && hasGap) {
				perimeter++
				perimeterMap[i][j] |= 1
				if !hasStarted {
					hasStarted = true
				}

				if hasStarted {
					hasGap = false
				}
			}

			if hasStarted && !markedArea[i][j] {
				hasGap = true
			}
		}
	}

	// right to left
	hasStarted, hasGap = false, false
	for i := 0; i < rows; i++ {
		for j := cols - 1; j >= 0; j-- {
			if markedArea[i][j] && (!hasStarted || hasStarted && hasGap) {
				perimeter++
				perimeterMap[i][j] |= 2
				if !hasStarted {
					hasStarted = true
				}

				if hasStarted {
					hasGap = false
				}
			}

			if hasStarted && !markedArea[i][j] {
				hasGap = true
			}
		}
	}

	// top to bottom
	hasStarted, hasGap = false, false
	for j := 0; j < cols; j++ {
		for i := 0; i < rows; i++ {
			if markedArea[i][j] && (!hasStarted || hasStarted && hasGap) {
				perimeter++
				perimeterMap[i][j] |= 4
				if !hasStarted {
					hasStarted = true
				}

				if hasStarted {
					hasGap = false
				}
			}

			if hasStarted && !markedArea[i][j] {
				hasGap = true
			}
		}
	}

	// bottom  to top
	hasStarted, hasGap = false, false
	for j := 0; j < cols; j++ {
		for i := rows - 1; i >= 0; i-- {
			if markedArea[i][j] && (!hasStarted || hasStarted && hasGap) {
				perimeter++
				perimeterMap[i][j] |= 8
				if !hasStarted {
					hasStarted = true
				}

				if hasStarted {
					hasGap = false
				}
			}

			if hasStarted && !markedArea[i][j] {
				hasGap = true
			}
		}
	}
	return
}
