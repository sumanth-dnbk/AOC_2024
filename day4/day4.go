package day4

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func NewSolver() day2day.Day {
	return Day4{}
}

type Day4 struct {
}

func (d Day4) ParseAndSolve(fileName string, part string) (string, error) {
	// Implement the logic to read and parse the input file
	matrix, err := d.parseInput(fileName)
	if err != nil {
		fmt.Errorf("Error reading input file: %v\n", err)
		return "", err
	}
	if fileName == "test.txt" {
		fmt.Println("Parsed input:", matrix)
	}
	if part == "part1" {
		return strconv.Itoa(d.solvePart1(matrix)), nil
	}
	if part == "part2" {
		return strconv.Itoa(int(d.solvePart2(matrix))), nil

	}
	return "", fmt.Errorf("invalid part specified: %s", part)
}

func (d *Day4) parseInput(fileName string) ([][]rune, error) {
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
	matrix := make([][]rune, len(rows))
	for i, row := range rows {
		matrix[i] = []rune(row)
	}
	return matrix, nil
}

func (d *Day4) solvePart1(matrix [][]rune) int {
	xmasCount := 0
	for r, _ := range matrix {
		for c, _ := range matrix[r] {
			if matrix[r][c] == 'X' {
				xmasCount += octaDirectionCheck(matrix, r, c)
			}
		}
	}
	return xmasCount
}

func octaDirectionCheck(matrix [][]rune, r int, c int) int {
	totalRows := len(matrix)
	totalCols := len(matrix[0])
	xmas := [4]rune{'X', 'M', 'A', 'S'}
	right := [4][2]int{{0, 0}, {0, 1}, {0, 2}, {0, 3}}
	left := [4][2]int{{0, 0}, {0, -1}, {0, -2}, {0, -3}}
	top := [4][2]int{{0, 0}, {-1, 0}, {-2, 0}, {-3, 0}}
	bottom := [4][2]int{{0, 0}, {1, 0}, {2, 0}, {3, 0}}
	topRight := [4][2]int{{0, 0}, {-1, 1}, {-2, 2}, {-3, 3}}
	topLeft := [4][2]int{{0, 0}, {-1, -1}, {-2, -2}, {-3, -3}}
	bottomRight := [4][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}}
	bottomLeft := [4][2]int{{0, 0}, {1, -1}, {2, -2}, {3, -3}}
	octaDir := make([][4][2]int, 8)
	octaDir[0] = right
	octaDir[1] = left
	octaDir[2] = top
	octaDir[3] = bottom
	octaDir[4] = topRight
	octaDir[5] = topLeft
	octaDir[6] = bottomRight
	octaDir[7] = bottomLeft
	xMasCount := 0
	for i := 0; i < 8; i++ {
		isXmas := true
		for j := 0; j < 4; j++ {
			x, y := octaDir[i][j][0], octaDir[i][j][1]
			if r+x < 0 || c+y < 0 || r+x >= totalRows || c+y >= totalCols || matrix[r+x][c+y] != xmas[j] {
				isXmas = false
				break
			}

		}
		if isXmas {
			xMasCount++
		}
	}
	return xMasCount
}

func (d *Day4) solvePart2(matrix [][]rune) int {
	xmasCount := 0
	for r, _ := range matrix {
		for c, _ := range matrix[r] {
			if matrix[r][c] == 'A' {
				xmasCount += crossCheck(matrix, r, c)
			}
		}
	}
	return xmasCount
}

func crossCheck(matrix [][]rune, r int, c int) (count int) {
	totalRows := len(matrix)
	totalCols := len(matrix[0])
	allPosToCheck := [4][2]int{{-1, -1}, {1, 1}, {1, -1}, {-1, 1}}
	for _, pos := range allPosToCheck {
		x, y := pos[0], pos[1]

		if r+x < 0 || c+y < 0 || r+x >= totalRows || c+y >= totalCols {
			return 0
		}
	}

	if (matrix[r-1][c-1] == 'M' && matrix[r+1][c+1] == 'S' || matrix[r-1][c-1] == 'S' && matrix[r+1][c+1] == 'M') && (matrix[r+1][c-1] == 'M' && matrix[r-1][c+1] == 'S' || matrix[r+1][c-1] == 'S' && matrix[r-1][c+1] == 'M') {
		return 1
	}

	return count
}
