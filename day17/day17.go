package day17

import (
	"AOC_2024/day2day"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func NewSolver() day2day.Day {
	return Day17{}
}

type Day17 struct {
}

func (d Day17) ParseAndSolve(fileName string, part string) (string, error) {
	// Implement the logic to read and parse the input file
	inputs, err := parseInput(fileName)
	if err != nil {
		fmt.Println("Error reading input file: %v\n", err)
		return "", err
	}
	if strings.HasSuffix(fileName, "test.txt") {
		fmt.Println("Parsed input:", inputs)
	}
	if part == "part1" {
		sum := solvePart1(inputs)
		return fmt.Sprint(sum), nil
	}

	if part == "part2" {
		sum := findA()
		return fmt.Sprint(sum), nil
	}

	return "", fmt.Errorf("invalid part specified: %s", part)
}

func findA() int {
	for i := range math.MaxInt {
		res := ((7 ^ (i / 7)) ^ 5) % 8
		if res == 2 {
			return i
			break
		}
	}
	return -1
}
func parseInput(fileName string) ([]string, error) {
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
	rowA := rows[0]
	rowB := rows[1]

	rowC := rows[2]

	rowProgram := rows[4]

	// A,B,C, PROGRAM
	inputs := make([]string, 4)

	res := strings.Split(rowA, ":")
	inputs[0] = strings.Trim(res[1], " ")

	res = strings.Split(rowB, ":")
	inputs[1] = strings.Trim(res[1], " ")

	res = strings.Split(rowC, ":")
	inputs[2] = strings.Trim(res[1], " ")

	res = strings.Split(rowProgram, ":")
	inputs[3] = strings.Trim(res[1], " ")

	return inputs, nil
}

const (
	A int = iota
	B
	C
)

func solvePart1(inputs []string) (output string) {
	Ax, _ := strconv.Atoi(inputs[0])
	Bx, _ := strconv.Atoi(inputs[1])
	Cx, _ := strconv.Atoi(inputs[2])
	regs := [3]int{Ax, Bx, Cx}
	stringCodes := strings.Split(inputs[3], ",")
	programCodes := make([]int, len(stringCodes))
	for i, stringCode := range stringCodes {
		programCodes[i], _ = strconv.Atoi(stringCode)
	}

	programCounter := 0
	var op strings.Builder

	for programCounter < len(programCodes) {
		opcode, operand := programCodes[programCounter], programCodes[programCounter+1]
		comboVal := getComboValue(operand, regs)
		literalVal := operand
		switch opcode {
		case 0: //adv
			denominator := 1 << comboVal
			regs[A] = regs[A] / denominator
		case 1: //bx1
			regs[B] = regs[B] ^ literalVal
		case 2: //bst
			regs[B] = comboVal % 8
		case 3: //jnz
			if regs[A] != 0 {
				programCounter = literalVal
				continue
			}
		case 4: //bxc
			regs[B] = regs[B] ^ regs[C]
		case 5: //out
			op.WriteString(fmt.Sprintf("%d,", comboVal%8))
		case 6: //bdy
			denominator := 1 << comboVal
			regs[B] = regs[A] / denominator
		case 7: //cdy
			denominator := 1 << comboVal
			regs[C] = regs[A] / denominator
		}
		programCounter += 2
	}
	if op.Len() > 0 {
		output = op.String()[:op.Len()-1]
	}
	return output
}

func getComboValue(operand int, regs [3]int) int {
	switch {
	case operand <= 3:
		return operand
	case operand <= 6:
		return regs[operand-4]
	}
	panic("shouldn't reach here")
}
