package day11

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func NewSolver() day2day.Day {
	return Day11{}
}

type Day11 struct {
}

func (d Day11) ParseAndSolve(fileName string, part string) (string, error) {
	// Implement the logic to read and parse the input file
	intArr, err := parseInput(fileName)
	if err != nil {
		fmt.Println("Error reading input file: %v\n", err)
		return "", err
	}
	if strings.HasSuffix(fileName, "test.txt") {
		fmt.Println("Parsed input:", intArr)
	}
	if part == "part1" {
		sum := solvePart1(intArr)
		return fmt.Sprint(sum), nil
	}
	if part == "part2" {

		start := time.Now()
		sum := solvePart2(intArr)
		elapsed := time.Since(start)
		fmt.Printf("Execution time for solvePart2: %s\n", elapsed)
		return fmt.Sprint(sum), nil
	}
	return "", fmt.Errorf("invalid part specified: %s", part)
}

func parseInput(fileName string) ([]int, error) {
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
	row := strings.Split(stringInput, " ")
	intArr := make([]int, len(row))

	for i, val := range row {
		intArr[i], err = strconv.Atoi(val)

		if err != nil {
			fmt.Printf("Error converting string to int: %v\n", err)
			return nil, err
		}
	}

	return intArr, nil
}

func solvePart1(input []int) int {
	curState := make([]int, 0)
	for _, val := range input {
		curState = append(curState, int(val))
	}
	for range 25 {
		updatedState := make([]int, 0)

		for _, val := range curState {
			switch {
			case val == 0:
				updatedState = append(updatedState, 1)

			case len(fmt.Sprint(val))%2 == 0:
				stringVal := fmt.Sprint(val)
				size := len((stringVal))
				leftHalf, _ := strconv.Atoi(stringVal[0 : size/2])
				rightHalf, _ := strconv.Atoi(stringVal[size/2:])
				updatedState = append(updatedState, int(leftHalf), int(rightHalf))

			default:
				updatedState = append(updatedState, int(val*2024))
			}
		}
		// fmt.Println("updated state after ", i, updatedState)
		curState = updatedState
	}
	return len(curState)
}

func solvePart2_using_slices(input []int) int {
	totalLen := 0
	curState := make([]int, 0)
	for _, val := range input {
		curState = make([]int, 0)
		updatedState := make([]int, 0)
		curState = append(curState, val)
		for i := range 75 {
			curLen := len(curState)
			curUpdatePtr := 0
			for j := range curLen {
				val := curState[j]
				switch {
				case val == 0:
					// updatedState[j] = 1
					updatedState = appendToSlice(updatedState, curUpdatePtr, 1)
					curUpdatePtr++

				case len(fmt.Sprint(val))%2 == 0:
					stringVal := fmt.Sprint(val)
					size := len((stringVal))
					leftHalf, _ := strconv.Atoi(stringVal[0 : size/2])
					rightHalf, _ := strconv.Atoi(stringVal[size/2:])
					updatedState = appendToSlice(updatedState, curUpdatePtr, leftHalf)
					curUpdatePtr++
					updatedState = appendToSlice(updatedState, curUpdatePtr, rightHalf)
					curUpdatePtr++

				default:
					updatedState = appendToSlice(updatedState, curUpdatePtr, val*2024)
					curUpdatePtr++
				}
			}
			// fmt.Println("updated state after ", i, updatedState)
			curState, updatedState = updatedState, curState
			fmt.Println(i, ":", len(curState))
		}
		totalLen += len(curState)
	}
	return totalLen
}

func appendToSlice(slice []int, curPtr, val int) []int {
	if len(slice) > curPtr {
		slice[curPtr] = val
	} else {
		slice = append(slice, val)
	}
	return slice
}

var memoize map[string]uint
var hits int

func solvePart2(input []int) uint {
	memoize = make(map[string]uint)
	hits := 0
	totalSize := uint(0)
	for i, val := range input {
		fmt.Println("Started processing ", i, val)
		totalSize += solveRecursilvely(uint(val), 0)
	}
	fmt.Sprintln(hits)
	return totalSize
}

func solveRecursilvely(val, iteration uint) uint {
	if memVal, exists := memoize[fmt.Sprintf("%d,%d", val, iteration)]; exists {
		hits++
		fmt.Println(hits)
		return memVal
	}
	if iteration >= 75 {
		return 1
	}
	count := uint(0)

	switch {
	case val == 0:
		count = solveRecursilvely(1, iteration+1)

	case len(fmt.Sprint(val))%2 == 0:
		stringVal := fmt.Sprint(val)
		size := len((stringVal))
		leftHalf, _ := strconv.Atoi(stringVal[0 : size/2])
		rightHalf, _ := strconv.Atoi(stringVal[size/2:])
		count = solveRecursilvely(uint(leftHalf), iteration+1) + solveRecursilvely(uint(rightHalf), iteration+1)

	default:
		count = solveRecursilvely(val*2024, iteration+1)
	}
	memoize[fmt.Sprintf("%d,%d", val, iteration)] = count
	return count
}
