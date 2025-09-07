package day14

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func NewSolver() day2day.Day {
	return Day14{}
}

type Day14 struct {
}

func (d Day14) ParseAndSolve(fileName string, part string) (string, error) {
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
		if strings.Contains(fileName, "test") {
			sum := solvePart1(input, 7, 11)
			return fmt.Sprint(sum), nil
		} else {
			sum := solvePart1(input, 103, 101)
			return fmt.Sprint(sum), nil
		}
	}

	if part == "part2" {
		if strings.Contains(fileName, "test") {
			sum := solvePart2(input, 7, 11)
			return fmt.Sprint(sum), nil
		} else {
			sum := solvePart2(input, 103, 101)
			return fmt.Sprint(sum), nil
		}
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
	machinesConfig := make([][]int, 0)
	config, err := regexp.Compile(`(\d+),(\d+) v=(-?\d+),(-?\d+)`)

	for i := 0; i < len(rows); i++ {
		// fmt.Println(rows[i])
		machineConfig := make([]int, 0)
		matches := config.FindStringSubmatch(rows[i])
		xPos, _ := strconv.Atoi(matches[2])
		yPos, _ := strconv.Atoi(matches[1])
		xVel, _ := strconv.Atoi(matches[4])
		yVel, _ := strconv.Atoi(matches[3])
		machineConfig = append(machineConfig, xPos, yPos, xVel, yVel)
		machinesConfig = append(machinesConfig, machineConfig)
	}

	return machinesConfig, nil
}

func solvePart1(machinesConfig [][]int, gridRows, gridCols int) (safetyFactor int) {
	// 0,1,2,3, (null quadrant for robot in the middle)
	quadrantRobotCount := make([]int, 5)
	for _, machineConfig := range machinesConfig {
		x, y, xVel, yVel := machineConfig[0], machineConfig[1], machineConfig[2], machineConfig[3]
		finalX, finalY := day2day.PositiveMod((x+100*xVel), gridRows), day2day.PositiveMod((y+100*yVel), gridCols)
		// fmt.Println((x + 100*xVel), (y + 100*yVel), finalX, finalY)
		quadrantRobotCount[getQuadrant(finalX, finalY, gridRows, gridCols)]++
	}
	safetyFactor = quadrantRobotCount[0] * quadrantRobotCount[1] * quadrantRobotCount[2] * quadrantRobotCount[3]
	return
}

func getQuadrant(xPos, yPos, gridRows, gridCols int) (quadrant int) {
	switch {
	case xPos < gridRows/2 && yPos < gridCols/2:
		return 0
	case xPos < gridRows/2 && yPos > gridCols/2:
		return 1
	case xPos > gridRows/2 && yPos < gridCols/2:
		return 2
	case xPos > gridRows/2 && yPos > gridCols/2:
		return 3
	default:
		return 4
	}
}

func solvePart2(machinesConfig [][]int, gridRows, gridCols int) (safetyFactor int) {

	grid := make([][]rune, gridRows)

	for iter := 1; ; iter++ {
		for i := range gridRows {
			grid[i] = make([]rune, gridCols)
			for j := range gridCols {
				grid[i][j] = ' '
			}
		}
		for _, machineConfig := range machinesConfig {

			x, y, xVel, yVel := machineConfig[0], machineConfig[1], machineConfig[2], machineConfig[3]
			nextX, nextY := day2day.PositiveMod((x+xVel), gridRows), day2day.PositiveMod((y+yVel), gridCols)
			grid[nextX][nextY] = '1'
			machineConfig[0], machineConfig[1] = nextX, nextY

			// quadrantRobotCount[getQuadrant(finalX, finalY, gridRows, gridCols)]++
		}
		// safetyFactor = quadrantRobotCount[0] * quadrantRobotCount[1] * quadrantRobotCount[2] * quadrantRobotCount[3]
		// for i := range gridRows {
		// 	fmt.Println(grid[i])
		// }
		if isPossibleTreePic(grid) {

			for i := range gridRows {

				for j := range gridCols {
					fmt.Printf("%c", grid[i][j])
				}
				fmt.Println()
			}
			fmt.Printf("iter : %d \n\n\n\n\n\n\n", iter)
			time.Sleep(500 * time.Millisecond)
			return iter
		}

	}
	return
}

// looking for continuous 1 in a row that form frame of the christmas tree pic
func isPossibleTreePic(grid [][]rune) bool {
	for i := range len(grid) {
		continuousRobotCount := 0
		hasBroken := true
		for j := range len(grid[0]) {
			if grid[i][j] != '1' {
				if continuousRobotCount > 25 && !hasBroken {
					return true
				}
				hasBroken = true
				continuousRobotCount = 0
			} else {
				hasBroken = false
				continuousRobotCount++
			}
		}
	}
	return false
}
