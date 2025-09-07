package day2

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func NewSolver() day2day.Day {
	return Day2{}
}

type Day2 struct {
}

func (d Day2) ParseAndSolve(fileName string, part string) (string, error) {
	// Implement the logic to read and parse the input file
	inputsList, err := d.parseInput(fileName)
	if err != nil {
		fmt.Errorf("Error reading input file: %v\n", err)
		return "", err
	}
	if fileName == "test.txt" {
		fmt.Println("Parsed input:", inputsList)
	}
	if part == "part1" {
		return strconv.Itoa(d.solvePart1(inputsList)), nil
	}
	if part == "part2" {
		return strconv.Itoa(int(d.solvePart2(inputsList))), nil

	}
	return "", fmt.Errorf("invalid part specified: %s", part)
}

func (d *Day2) solvePart1(reports [][]int) int {

	safeReportsCount := 0
	for _, report := range reports {
		fmt.Println("Original Report is", report)
		if isAbsoluteltySafe(report) {
			fmt.Println("safe")
			safeReportsCount++
		} else {
			fmt.Println("unsafe")
		}
	}
	fmt.Println("safe report coutn", safeReportsCount)
	return safeReportsCount
}

func (d *Day2) solvePart2(reports [][]int) int {
	safeReportsCount := 0
	for _, report := range reports {
		fmt.Println("+++++++++++++++++++++++++++++++++++++++++++++++++++++++")
		fmt.Println("Original Report is", report)
		if isAbsoluteltySafe(report) || isSafeEnoughBrute(report) {
			fmt.Println("safe")
			safeReportsCount++
		} else {
			fmt.Println("unsafe")
		}
	}

	fmt.Println("safe report coutn", safeReportsCount)
	return safeReportsCount
}

func isAbsoluteltySafe(report []int) bool {

	safeIncreaseMin := 1
	safeIncreseMax := 3
	var (
		isInc  bool
		isSafe bool = true
	)
	if report[0] < report[1] {
		isInc = true
	} else if report[0] > report[1] {
		isInc = false
	}

	for i := 0; i < len(report)-1; i++ {
		diff := 0
		if isInc {
			diff = report[i+1] - report[i]
		} else {
			diff = report[i] - report[i+1]
		}
		if diff < safeIncreaseMin || diff > safeIncreseMax {
			// fmt.Println("not safe", report[i], report[i+1])
			isSafe = false
			break
		}
	}
	return isSafe
}

func isSafeEnough(report []int) bool {
	safeIncreaseMin := 1
	safeIncreseMax := 3
	diffList := make([]int, len(report)-1)
	negDiffCount := 0
	for i := 0; i < len(report)-1; i++ {
		diffList[i] = report[i] - report[i+1]
		if diffList[i] < 0 {
			negDiffCount++
		}
	}
	if negDiffCount > 1 {
		for i, val := range diffList {
			diffList[i] = val * -1
		}
	}

	anamolyCount := 0
	lastFoundAnamolyPos := -1
	for i, diff := range diffList {
		if diff < safeIncreaseMin || diff > safeIncreseMax {
			anamolyCount++
			lastFoundAnamolyPos = i
		}
	}

	if anamolyCount > 2 {
		return false
	}
	if lastFoundAnamolyPos == len(diffList)-1 {
		lastFoundAnamolyPos += 1
	}
	modifiedReport := append(report[:lastFoundAnamolyPos], report[lastFoundAnamolyPos+1:]...)
	fmt.Println("Modified Report is", modifiedReport)
	return isAbsoluteltySafe(modifiedReport)
}

func isSafeEnoughBrute(report []int) bool {
	fmt.Println("input to brute force is ", report)
	for i := 0; i < len(report); i++ {
		reportCopy := make([]int, len(report))
		copy(reportCopy, report)
		// fmt.Println("Inputs  before call", i, report, report[:i], report[i+1:])
		modifiedReport := append(reportCopy[:i], reportCopy[i+1:]...)
		// fmt.Println("Modified report is ", modifiedReport)
		isSafe := isAbsoluteltySafe(modifiedReport)
		// fmt.Println("Modified Report is", i, modifiedReport, report, report[:i], report[i+1:])
		if isSafe {
			return true
		}
	}
	return false
}

func (d *Day2) parseInput(fileName string) ([][]int, error) {
	fmt.Println("flow reached parseInput")
	// Implement the logic to read and parse the input file
	byteInput, err := os.ReadFile(fileName)
	//convert byteInput to []string
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		return nil, err
	}

	lines := string(byteInput)
	if len(lines) == 0 {
		return nil, fmt.Errorf("input file is empty")
	}
	// Split the lines by newline character
	parsedInput := strings.Split(lines, "\n")
	if len(parsedInput) == 0 {
		return nil, fmt.Errorf("no valid input found in the file")
	}
	inputsMatrix := make([][]int, len(parsedInput))
	for i, line := range parsedInput {
		line = strings.TrimSpace(line)
		lineValues := strings.Split(line, " ")
		inputsMatrix[i] = make([]int, 0)
		for _, input := range lineValues {
			num, err := strconv.Atoi(input)
			if err != nil {
				return nil, fmt.Errorf("invalid number in line %d: %s", i+1, input)
			}
			inputsMatrix[i] = append(inputsMatrix[i], num)
		}
	}

	return inputsMatrix, nil
}
