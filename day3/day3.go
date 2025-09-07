package day3

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Day3 struct {
}

func NewSolver() day2day.Day {
	return Day3{}
}
func (d Day3) ParseAndSolve(fileName string, part string) (string, error) {
	// Implement the logic to read and parse the input file
	instructions, err := d.parseInput(fileName)
	if err != nil {
		fmt.Errorf("Error reading input file: %v\n", err)
		return "", err
	}
	if fileName == "test.txt" {
		fmt.Println("Parsed input:", instructions)
	}
	if part == "part1" {
		return strconv.Itoa(d.solvePart1(instructions)), nil
	}
	if part == "part2" {
		return strconv.Itoa(int(d.solvePart2(instructions))), nil

	}
	return "", fmt.Errorf("invalid part specified: %s", part)
}

func (d *Day3) solvePart1(instructions []string) int {
	sum := 0
	for i, instruction := range instructions {
		// instruction is of type mul(x,y) so starting from x till y
		instruction = instruction[4 : len(instruction)-1]
		operands := strings.Split(instruction, ",")
		x, err := strconv.Atoi(operands[0])
		if err != nil {
			fmt.Printf("Error converting operand to int: %v\n", err)
		}
		y, err := strconv.Atoi(operands[1])
		if err != nil {
			fmt.Printf("Error converting operand to int: %v\n", err)
		}
		fmt.Printf("instruction: %v , operaands : %v , %v \n", instructions[i], x, y)
		sum += x * y
	}
	return sum
}

func (d *Day3) solvePart2(instructions []string) int {
	sum := 0
	isExecutionEnabled := true
	for i, instruction := range instructions {
		fmt.Println(" instruction is ", instruction)
		if instruction == "do()" {
			isExecutionEnabled = true
			continue
		} else if !isExecutionEnabled && (strings.HasPrefix(instruction, "mul")) {
			continue
		} else if instruction == "don't()" {
			isExecutionEnabled = false
			continue
		}

		// instruction is of type mul(x,y) so starting from x till y
		instruction = instruction[4 : len(instruction)-1]
		operands := strings.Split(instruction, ",")
		x, err := strconv.Atoi(operands[0])
		if err != nil {
			fmt.Printf("Error converting operand to int: %v\n", err)
		}
		y, err := strconv.Atoi(operands[1])
		if err != nil {
			fmt.Printf("Error converting operand to int: %v\n", err)
		}
		fmt.Printf("Executing instruction: %v , operaands : %v , %v \n", instructions[i], x, y)
		sum += x * y
	}
	return sum
}

func (d *Day3) parseInput(fileName string) ([]string, error) {
	fmt.Println("flow reached parseInput")
	// Implement the logic to read and parse the input file
	byteInput, err := os.ReadFile(fileName)
	//convert byteInput to []string
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		return nil, err
	}

	program := string(byteInput)
	if len(program) == 0 {
		return nil, fmt.Errorf("input file is empty")
	}
	pattern, err := regexp.Compile(`(mul\(\d*,\d*\))|(do\(\))|(don\'t\(\))`)
	if err != nil {
		return nil, fmt.Errorf("error compiling regex: %v", err)
	}
	// -1 is to specify to return all the matches for the pattern in the program
	// pattern.fin
	return pattern.FindAllString(program, -1), nil
}
