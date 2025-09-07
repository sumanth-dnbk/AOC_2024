package day7

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func NewSolver() day2day.Day {
	return Day7{}
}

type Day7 struct {
}

func (d Day7) ParseAndSolve(fileName string, part string) (string, error) {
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

func parseInput(fileName string) ([][]int64, error) {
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
	inputs := make([][]int64, len(rows))

	for i, row := range rows {
		// fmt.Println("row is ", row)
		keyValues := strings.Split(row, ":")
		var intInputsRow []int64
		key, err := strconv.Atoi(keyValues[0])
		if err != nil {
			return nil, fmt.Errorf("error parsing key: %v", err)
		}
		// fmt.Println("key` is ", key)
		intInputsRow = append(intInputsRow, int64(key))
		keyValues[1] = strings.TrimSpace(keyValues[1])
		for _, value := range strings.Split(keyValues[1], " ") {
			value, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("error parsing value: %v, %v ", value, err)
			}
			intInputsRow = append(intInputsRow, int64(value))
		}
		inputs[i] = intInputsRow
	}

	return inputs, nil
}

func solvePart1(grid [][]int64) (count int64) {
	for _, row := range grid {
		if solve(row[0], row[1], row[2:], 0) {
			count += row[0]
		}
	}
	return count
}

func solve(expectedResult int64, curResult int64, operands []int64, curPos int) bool {
	if len(operands) == curPos {
		// fmt.Println("expected vs current", expectedResult, curResult)
		if curResult == expectedResult {
			return true

		} else {
			return false
		}
	}

	return solve(expectedResult, curResult*operands[curPos], operands, curPos+1) || solve(expectedResult, curResult+operands[curPos], operands, curPos+1)
}

func solvePart2(grid [][]int64) (count int64) {
	for _, row := range grid {
		if solve2(row[0], row[1], row[2:], 0) {
			count += row[0]
		}
	}
	return count
}

// adding concurrency to the solution for speeding up the execution
func solvePart2Concurrency(grid [][]int64) (count int64) {
	op := make(chan int64)
	for _, row := range grid {
		go func() {

			if solve2(row[0], row[1], row[2:], 0) {
				op <- row[0]
			} else {
				op <- 0
			}
		}()

	}

	for i := 0; i < len(grid); i++ {
		count += <-op
	}
	return count
}

func solve2(expectedResult int64, curResult int64, operands []int64, curPos int) bool {
	if len(operands) == curPos {
		// fmt.Println("expected vs current", expectedResult, curResult)
		if curResult == expectedResult {
			return true

		} else {
			return false
		}
	}
	val := fmt.Sprintf("%v%v", curResult, operands[curPos])
	appendedVal, err := strconv.Atoi(val)
	if err != nil {
		fmt.Printf("Error parsing appended value: %v, %v ", val, err)
	}

	return solve2(expectedResult, curResult*operands[curPos], operands, curPos+1) || solve2(expectedResult, curResult+operands[curPos], operands, curPos+1) || solve2(expectedResult, int64(appendedVal), operands, curPos+1)
}
