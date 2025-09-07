package day13

import (
	"AOC_2024/day2day"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func NewSolver() day2day.Day {
	return Day13{}
}

type Day13 struct {
}

func (d Day13) ParseAndSolve(fileName string, part string) (string, error) {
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
	button, err := regexp.Compile(`X\+(\d+), Y\+(\d+)`)
	prize, err := regexp.Compile(`X=(\d+), Y=(\d+)`)
	for i := 0; i < len(rows); {
		// fmt.Println(rows[i])
		machineConfig := make([]int, 0)
		aMatches := button.FindStringSubmatch(rows[i])
		// fmt.Println("amatches", aMatches)
		xMov, _ := strconv.Atoi(aMatches[1])
		yMov, _ := strconv.Atoi(aMatches[2])

		machineConfig = append(machineConfig, xMov, yMov)

		bMatches := button.FindStringSubmatch(rows[i+1])
		xMov, _ = strconv.Atoi(bMatches[1])
		yMov, _ = strconv.Atoi(bMatches[2])
		machineConfig = append(machineConfig, xMov, yMov)

		prizeMatches := prize.FindStringSubmatch(rows[i+2])
		xMov, _ = strconv.Atoi(prizeMatches[1])
		yMov, _ = strconv.Atoi(prizeMatches[2])
		machineConfig = append(machineConfig, xMov, yMov)
		machinesConfig = append(machinesConfig, machineConfig)
		i = i + 4
	}

	return machinesConfig, nil
}

func solvePart1(machinesConfig [][]int) (totalCost int) {

	for _, machineConfig := range machinesConfig {
		aX, aY, bX, bY, tX, tY := machineConfig[0], machineConfig[1], machineConfig[2], machineConfig[3], machineConfig[4], machineConfig[5]
		maxAPresses := tX / aX
		minCost := math.MaxInt
		for aPresses := maxAPresses; aPresses >= 0; aPresses-- {
			remX := tX - aPresses*aX
			if remX%bX == 0 {
				bPresses := remX / bX
				if aY*aPresses+bY*bPresses == tY {
					minCost = min(minCost, aPresses*3+bPresses*1)
				}
			}
		}
		if minCost != math.MaxInt {
			fmt.Print(minCost, " ")
			totalCost += minCost
		}
	}

	return
}

func solvePart2(machinesConfig [][]int) (totalCost int) {
	for _, machineConfig := range machinesConfig {
		aX, aY, bX, bY, tX, tY := machineConfig[0], machineConfig[1], machineConfig[2], machineConfig[3], 10000000000000+machineConfig[4], 10000000000000+machineConfig[5]
		aPresses := (tX*bY - tY*bX) / (aX*bY - aY*bX)
		bPresses := (tX - aPresses*aX) / bX

		if (aPresses*aX+bPresses*bX == tX) && (aPresses*aY+bPresses*bY == tY) {
			fmt.Print((aPresses*3 + bPresses*1), " ")
			totalCost += (aPresses*3 + bPresses*1)
		} else {
			// fmt.Println("Inf", " ")
		}
	}
	return
}
