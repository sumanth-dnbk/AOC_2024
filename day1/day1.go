package day1

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func NewSolver() day2day.Day {
	return Day1{}
}

type Day1 struct {
}

func (d Day1) ParseAndSolve(fileName string, part string) (string, error) {
	// Implement the logic to read and parse the input file
	list1, list2, err := d.parseInput(fileName)
	if err != nil {
		fmt.Errorf("Error reading input file: %v\n", err)
		return "", err
	}
	// sort list1 and list2
	if len(list1) == 0 || len(list2) == 0 {
		return "", fmt.Errorf("input lists are empty")
	}
	fmt.Println("Parsed input:", list1, list2)
	if part == "part1" {
		return strconv.Itoa(d.solvePart1(list1, list2)), nil
	}
	if part == "part2" {
		return strconv.Itoa(int(d.solvePart2(list1, list2))), nil

	}
	return "", fmt.Errorf("invalid part specified: %s", part)
}

func (d *Day1) solvePart1(list1 []int, list2 []int) int {
	sort.Ints(list1)
	sort.Ints(list2)
	diffSum := 0
	for i := range len(list1) {
		if list1[i] > list2[i] {
			diffSum += list1[i] - list2[i]
		} else {
			diffSum += list2[i] - list1[i]
		}
	}
	return diffSum
}

func (d *Day1) solvePart2(list1 []int, list2 []int) int64 {
	list2FreqMap := make(map[int]int64)
	for _, num := range list2 {
		list2FreqMap[num]++
	}
	var freqSum int64
	for _, num := range list1 {
		if freq, exists := list2FreqMap[num]; exists {
			freqSum += int64(num) * freq
		}
	}
	return freqSum

}

func (d *Day1) parseInput(fileName string) ([]int, []int, error) {
	fmt.Println("flow reached parseInput")
	// Implement the logic to read and parse the input file
	byteInput, err := os.ReadFile(fileName)
	//convert byteInput to []string
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		return nil, nil, err
	}
	fmt.Println("flow after reading file")
	// Assuming the input is newline-separated, split it into lines
	lines := string(byteInput)
	if len(lines) == 0 {
		return nil, nil, fmt.Errorf("input file is empty")
	}
	// Split the lines by newline character
	parsedInput := strings.Split(lines, "\n")
	if len(parsedInput) == 0 {
		return nil, nil, fmt.Errorf("no valid input found in the file")
	}
	var list1 []int
	var list2 []int
	for _, line := range parsedInput {
		line = strings.TrimSpace(line)
		locations := strings.Split(line, "   ")
		if len(locations) != 2 {
			return nil, nil, fmt.Errorf("invalid input format in line: %s", line)
		}
		num1, _ := strconv.Atoi(locations[0])
		list1 = append(list1, num1)
		// Assuming locations[1] is also an integer, convert it to int
		// If it's not an integer, handle the conversion accordingly
		num2, _ := strconv.Atoi(locations[1])

		list2 = append(list2, num2)
	}

	return list1, list2, nil
}
