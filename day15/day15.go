package day15

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"strings"
)

func NewSolver() day2day.Day {
	return Day15{}
}

type Day15 struct {
}

func (d Day15) ParseAndSolve(fileName string, part string) (string, error) {
	// Implement the logic to read and parse the input file
	grid, directions, err := parseInput(fileName)
	if err != nil {
		fmt.Println("Error reading input file: %v\n", err)
		return "", err
	}
	if strings.HasSuffix(fileName, "test.txt") {
		fmt.Println("Parsed input:", grid, directions)
	}
	if part == "part1" {
		sum := solvePart1(grid, directions)
		return fmt.Sprint(sum), nil
	}

	if part == "part2" {
		grid2 := convertInputToPart2(grid)
		sum := solvePart2(grid2, directions)
		return fmt.Sprint(sum), nil
	}

	return "", fmt.Errorf("invalid part specified: %s", part)
}

func parseInput(fileName string) ([][]rune, []rune, error) {
	fmt.Println("flow reached parseInput")
	// Implement the logic to read and parse the input file
	byteInput, err := os.ReadFile(fileName)
	//convert byteInput to []string
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		return nil, nil, err
	}

	stringInput := string(byteInput)
	if len(stringInput) == 0 {
		return nil, nil, fmt.Errorf("input file is empty")
	}
	rows := strings.Split(stringInput, "\n")
	grid := make([][]rune, 0)
	for len(rows[0]) != 0 {
		grid = append(grid, []rune(rows[0]))
		rows = rows[1:]
	}
	// now we reached a empty row so we skip it
	rows = rows[1:]
	directions := make([]rune, 0)
	for _, row := range rows {
		directions = append(directions, []rune(row)...)
	}

	return grid, directions, nil
}

func convertInputToPart2(grid [][]rune) (grid2 [][]rune) {
	rowLen, colLen := len(grid), len(grid[0])
	grid2 = make([][]rune, 0)
	for i := range rowLen {
		grid2Row := make([]rune, 0)
		for j := range colLen {
			switch grid[i][j] {
			case '#':
				grid2Row = append(grid2Row, '#', '#')
			case '.':
				grid2Row = append(grid2Row, '.', '.')
			case 'O':
				grid2Row = append(grid2Row, '[', ']')
			case '@':
				grid2Row = append(grid2Row, '@', '.')
			}
		}
		grid2 = append(grid2, grid2Row)
	}
	return
}

func solvePart1(grid [][]rune, directions []rune) (boxesSum int) {
	rowsLen, colsLen := len(grid), len(grid[0])
	curX, curY := 0, 0
outerLoop:
	for i := range rowsLen {
		for j := range colsLen {
			if grid[i][j] == '@' {
				curX, curY = i, j
				break outerLoop
			}
		}
	}
	displayGrid(grid)
	for _, direction := range directions {
		fmt.Printf("direction: %c \n", direction)
		switch direction {
		case '^':
			curX, curY = tryAndMove(grid, curX, curY, -1, 0)
		case '>':
			curX, curY = tryAndMove(grid, curX, curY, 0, 1)
		case '<':
			curX, curY = tryAndMove(grid, curX, curY, 0, -1)
		case 'v':
			curX, curY = tryAndMove(grid, curX, curY, 1, 0)
		}
		displayGrid(grid)
	}

	for i := range rowsLen {
		for j := range colsLen {
			if grid[i][j] == 'O' {
				boxesSum += (100*i + j)
			}
		}
	}
	return
}

func displayGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Printf("%c\n", row)
	}
}

// func tryAndMove(grid [][]rune, curX, curY, xDir, yDir int) (int, int) {
// 	switch grid[curX+xDir][curY+yDir] {
// 	case '.':
// 		swapPos(grid, curX, curY, curX+xDir, curY+yDir)
// 		return curX + xDir, curY + yDir
// 	case '#':
// 		return curX, curY
// 	case 'O':
// 		if tryAndBulldoze(grid, curX+xDir, curY+yDir, xDir, yDir) {
// 			swapPos(grid, curX, curY, curX+xDir, curY+yDir)
// 			return curX + xDir, curY + yDir
// 		}
// 		return curX, curY
// 	}
// 	panic("shouldn't even get to this situation")
// 	return -1, -1
// }

func tryAndBulldoze(grid [][]rune, startX, startY, xDir, yDir int) (canMove bool) {
	curX, curY := startX, startY
	for {
		switch grid[curX][curY] {
		case '.':
			{
				for curX != startX || curY != startY {
					swapPos(grid, curX, curY, curX-xDir, curY-yDir)
					curX, curY = curX-xDir, curY-yDir
				}
				return true
			}
		case '#':
			return false
		case 'O', '[', ']':
			curX, curY = curX+xDir, curY+yDir
		}
	}
	return
}

func swapPos(grid [][]rune, aX, aY, bX, bY int) {
	grid[aX][aY], grid[bX][bY] = grid[bX][bY], grid[aX][aY]
}

func solvePart2(grid [][]rune, directions []rune) (boxesSum int) {
	rowsLen, colsLen := len(grid), len(grid[0])
	curX, curY := 0, 0
outerLoop:
	for i := range rowsLen {
		for j := range colsLen {
			if grid[i][j] == '@' {
				curX, curY = i, j
				break outerLoop
			}
		}
	}
	// displayGrid(grid)
	for _, direction := range directions {
		fmt.Printf("direction: %c \n", direction)
		switch direction {
		case '^':
			curX, curY = tryAndMove(grid, curX, curY, -1, 0)
		case '>':
			curX, curY = tryAndMove(grid, curX, curY, 0, 1)
		case '<':
			curX, curY = tryAndMove(grid, curX, curY, 0, -1)
		case 'v':
			curX, curY = tryAndMove(grid, curX, curY, 1, 0)
		}
		// displayGrid(grid)
	}

	for i := range rowsLen {
		for j := range colsLen {
			if grid[i][j] == '[' {
				boxesSum += (100*i + j)
			}
		}
	}
	return
}

func tryAndMove(grid [][]rune, curX, curY, xDir, yDir int) (int, int) {
	switch grid[curX+xDir][curY+yDir] {
	case '.':
		swapPos(grid, curX, curY, curX+xDir, curY+yDir)
		return curX + xDir, curY + yDir
	case '#':
		return curX, curY
	case 'O':
		if tryAndBulldoze(grid, curX+xDir, curY+yDir, xDir, yDir) {
			swapPos(grid, curX, curY, curX+xDir, curY+yDir)
			return curX + xDir, curY + yDir
		}
		return curX, curY
	case '[':
		if xDir == 0 {
			if tryAndBulldoze(grid, curX+xDir, curY+yDir, xDir, yDir) {
				swapPos(grid, curX, curY, curX+xDir, curY+yDir)
				return curX + xDir, curY + yDir
			}
		} else {
			if canMoveVertically(grid, curX+xDir, curY+yDir, xDir, yDir) {
				// we call move Vertically method on both left bracket and right bracket
				moveVertically(grid, curX+xDir, curY+yDir, xDir, yDir)
				moveVertically(grid, curX+xDir, curY+1+yDir, xDir, yDir)
				swapPos(grid, curX, curY, curX+xDir, curY+yDir)
				return curX + xDir, curY + yDir
			}
		}
		return curX, curY
	case ']':
		if xDir == 0 {
			if tryAndBulldoze(grid, curX+xDir, curY+yDir, xDir, yDir) {
				swapPos(grid, curX, curY, curX+xDir, curY+yDir)
				return curX + xDir, curY + yDir
			}
		} else {
			if canMoveVertically(grid, curX+xDir, curY-1+yDir, xDir, yDir) {
				// we call move Vertically method on both left bracket and right bracket
				moveVertically(grid, curX+xDir, curY-1+yDir, xDir, yDir)
				moveVertically(grid, curX+xDir, curY+yDir, xDir, yDir)
				swapPos(grid, curX, curY, curX+xDir, curY+yDir)
				return curX + xDir, curY + yDir
			}
		}
		return curX, curY
	}
	panic("shouldn't even get to this situation")
	return -1, -1
}

func canMoveVertically(grid [][]rune, lbX, lbY, xDir, yDir int) bool {

	// first we check if we can move left bracket by checking what is next to it vertically
	lbNextX, lbNextY := lbX+xDir, lbY+yDir
	canMoveLB := false
	switch grid[lbNextX][lbNextY] {
	case '#':
		canMoveLB = false
	case '.':
		canMoveLB = true
	case '[':
		canMoveLB = canMoveVertically(grid, lbNextX, lbNextY, xDir, yDir)
	case ']':
		canMoveLB = canMoveVertically(grid, lbNextX, lbNextY-1, xDir, yDir)
	}

	canMoveRB := false
	if canMoveLB {
		// now we check if we can move right Bracket by checking what is next to it Vertically
		rbNextX, rbNextY := lbX+xDir, lbY+1+yDir
		switch grid[rbNextX][rbNextY] {
		case '#':
			canMoveRB = false
		case '.':
			canMoveRB = true
		case '[':
			canMoveRB = canMoveVertically(grid, rbNextX, rbNextY, xDir, yDir)
		case ']':
			canMoveRB = canMoveVertically(grid, rbNextX, rbNextY-1, xDir, yDir)
		}
	}
	return canMoveLB && canMoveRB
}

func moveVertically(grid [][]rune, bX, bY, xDir, yDir int) {
	bNextX, bNextY := bX+xDir, bY+yDir
	for {
		switch grid[bNextX][bNextY] {
		case '.':
			swapPos(grid, bX, bY, bNextX, bNextY)
			return
		case '[':
			moveVertically(grid, bNextX, bNextY, xDir, yDir)
			moveVertically(grid, bNextX, bNextY+1, xDir, yDir)
		case ']':
			moveVertically(grid, bNextX, bNextY-1, xDir, yDir)
			moveVertically(grid, bNextX, bNextY, xDir, yDir)
		}
	}
}
