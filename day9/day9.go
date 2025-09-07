package day9

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func NewSolver() day2day.Day {
	return Day9{}
}

type Day9 struct {
}

func (d Day9) ParseAndSolve(fileName string, part string) (string, error) {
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
	row := strings.Split(stringInput, "")
	intArr := make([]int, len(row))

	for i, val := range row {
		// fmt.Println("row is ", row)
		intArr[i], err = strconv.Atoi(val)
		if err != nil {
			return nil, fmt.Errorf("error parsing value: %v", err)
		}
	}

	return intArr, nil
}

func solvePart1(intArr []int) (checkSum int64) {
	//separate blocksFreq and spaces
	blocksFreq := make([]int, 0)
	spacesFreq := make([]int, 0)
	res := make([]int64, 0)
	for i, val := range intArr {
		if i%2 == 0 {
			blocksFreq = append(blocksFreq, val)
		} else {
			spacesFreq = append(spacesFreq, val)
		}
	}

	curBlockIndex := 0
	curLastBlockIndex := len(blocksFreq) - 1
	curSpaceIndex := 0
outerloop:
	for curBlockIndex < len(blocksFreq) && curBlockIndex <= curLastBlockIndex {
		for ; blocksFreq[curBlockIndex] > 0; blocksFreq[curBlockIndex]-- {
			res = append(res, int64(curBlockIndex))
		}
		curBlockIndex++
		fmt.Println("res is ", checkSum)
		for ; spacesFreq[curSpaceIndex] > 0; spacesFreq[curSpaceIndex]-- {
			if blocksFreq[curLastBlockIndex] == 0 {
				curLastBlockIndex--
				if curLastBlockIndex < curBlockIndex {
					break outerloop
				}
			}
			res = append(res, int64(curLastBlockIndex))
			blocksFreq[curLastBlockIndex]--
		}
		curSpaceIndex++
	}
	for i, val := range res {
		checkSum += int64(i) * val
	}
	return checkSum
}

func solvePart2(intArr []int) (checkSum int64) {
	memoryLayout := make([]int, 0)
	spaceAtIndexMap := make(map[int]int)
	fileSizeMap := make(map[int]int)
	for i, size := range intArr {
		if i%2 == 0 {
			for range size {
				memoryLayout = append(memoryLayout, i/2)
			}
			fileSizeMap[i/2] = size
		} else {
			spaceAtIndexMap[len(memoryLayout)] = size
			for range size {
				memoryLayout = append(memoryLayout, -1)
			}
		}
	}
	// fmt.Println("memory layout ", memoryLayout)
	// start from back
	for rightIndex := len(memoryLayout) - 1; rightIndex >= 0; rightIndex-- {
		// if it is a file
		if memoryLayout[rightIndex] != -1 {
			fileIndex := memoryLayout[rightIndex]
			fileSize := fileSizeMap[fileIndex]

		moveFile:
			// start from left and find the space
			for leftIndex := 0; leftIndex < rightIndex; leftIndex++ {
				val := memoryLayout[leftIndex]
				// foudn empty space
				if val == -1 {
					// checking if we can fit the file at this space
					if spaceAtIndexMap[leftIndex] >= fileSize {
						for j := leftIndex; j < leftIndex+fileSize; j++ {
							memoryLayout[j] = fileIndex
						}

						// since we moved the file to the leftmost space,mnow we fill the previous file location with empty space
						for j := rightIndex; j > rightIndex-fileSize; j-- {
							memoryLayout[j] = -1
						}

						// if there was any space left in the leftMost index after moving the file we track it
						if spaceAtIndexMap[leftIndex] > fileSize {
							spaceAtIndexMap[leftIndex+fileSize] = spaceAtIndexMap[leftIndex] - fileSize
							delete(spaceAtIndexMap, leftIndex)
						}
						// fmt.Println("memoryLayout  ", memoryLayout)
						break moveFile
					}
				}
			}
		}
	}
	for i, val := range memoryLayout {
		if val != -1 {
			checkSum += int64(i * val)
		}
	}
	return
}
