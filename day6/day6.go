package day6

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func NewSolver() day2day.Day {
	return Day6{}
}

type Day6 struct {
}

func (d Day6) ParseAndSolve(fileName string, part string) (string, error) {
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
		return strconv.Itoa(sum), nil
	}
	if part == "part2" {

		sum := solvePart2(grid)
		return strconv.Itoa(sum), nil
	}
	return "", fmt.Errorf("invalid part specified: %s", part)
}

func parseInput(fileName string) ([][]rune, error) {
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
	grid := make([][]rune, len(rows))

	for i, row := range rows {
		grid[i] = []rune(row)
	}
	return grid, nil
}

func solvePart1(grid [][]rune) (count int) {
	rowPos, colPos := getStartPos(grid)
	// top, right, down, left
	dirSwitch := [][]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
	curDir := 0 // we start going top first
	hasEnteredTile := make([][]bool, len(grid))
	for i := range hasEnteredTile {
		hasEnteredTile[i] = make([]bool, len(grid[0]))
	}
	fmt.Println("starting pos ", rowPos, colPos)
	i, j := rowPos, colPos
	// changing ^ given in input to .
	grid[i][j] = '.'
	// already standing on existing tile so start with 1
	count = 1
	for {
		// fmt.Println(i, j)
		nextI, nextJ := i+dirSwitch[curDir][0], j+dirSwitch[curDir][1]
		if nextI < 0 || nextJ < 0 || nextI >= len(grid) || nextJ >= len(grid[0]) {
			break
		} else if grid[nextI][nextJ] == '#' {
			curDir = (curDir + 1) % 4
			// we do not move to next tile, instead we stay in the same tile and change direction
		} else if grid[nextI][nextJ] == '.' {
			if !hasEnteredTile[nextI][nextJ] {
				hasEnteredTile[nextI][nextJ] = true
				count++
			}
			i, j = nextI, nextJ
		}
	}
	fmt.Println("endpos ", i, j)
	return count
}

func getStartPos(grid [][]rune) (rowPos int, colPos int) {
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == '^' {
				return i, j
			}
		}
	}
	return -1, -1
}
func hasLoopDetected(grid [][]rune, startPosX int, startPosY int) bool {
	// fmt.Println("Has loop detected", startPosX, startPosY)
	hasAlreadySteppedOn := make([][]bool, len(grid))
	for i := range hasAlreadySteppedOn {
		hasAlreadySteppedOn[i] = make([]bool, len(grid[0]))
	}

	realAndExtendedTraversal := make([][]map[int]bool, len(grid))
	for i := range realAndExtendedTraversal {
		realAndExtendedTraversal[i] = make([]map[int]bool, len(grid[0]))
	}

	dirSwitch := [][]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
	curDir := 0 // we start going top first
	i, j := startPosX, startPosY
	for {
		if realAndExtendedTraversal[i][j] == nil {
			realAndExtendedTraversal[i][j] = make(map[int]bool)
		}
		realAndExtendedTraversal[i][j][curDir] = true
		// fmt.Println(i, j)
		nextI, nextJ := i+dirSwitch[curDir][0], j+dirSwitch[curDir][1]
		if nextI < 0 || nextJ < 0 || nextI >= len(grid) || nextJ >= len(grid[0]) {
			break
		} else if grid[nextI][nextJ] == '#' {
			curDir = (curDir + 1) % 4
			// if realAndExtendedTraversal[i][j][curDir] {
			// 	return true
			// }
			// we do not move to next tile, instead we stay in the same tile and change direction
		} else if grid[nextI][nextJ] == '.' {
			if realAndExtendedTraversal[nextI][nextJ][curDir] {
				return true
			}
			i, j = nextI, nextJ
		}
	}
	return false
}

// brute forced it, not elegant solution but it worked
func solvePart2(grid [][]rune) (obstacleCount int) {
	startPosX, startPosY := getStartPos(grid)
	grid[startPosX][startPosY] = '.'
	// top, right, down, left
	for i := range grid {
		for j := range grid[0] {
			if !(i == startPosX && j == startPosY) && (grid[i][j] == '.') {
				grid[i][j] = '#'
				if hasLoopDetected(grid, startPosX, startPosY) {
					fmt.Println("Looop pos", i, j)
					obstacleCount++
				}
				grid[i][j] = '.'
			}
		}
	}
	return obstacleCount
}
func solvePart2_1(grid [][]rune) (obstacleCount int) {
	startPosX, startPosY := getStartPos(grid)
	// top, right, down, left
	dirSwitch := [][]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
	curDir := 0 // we start going top first
	realAndExtendedTraversal := make([][]map[int]bool, len(grid))
	for i := range realAndExtendedTraversal {
		realAndExtendedTraversal[i] = make([]map[int]bool, len(grid[0]))
	}
	fmt.Println("starting pos ", startPosX, startPosY)
	i, j := startPosX, startPosY
	// changing ^ given in input to .
	grid[i][j] = '.'

	// to mark the steps guard has already walked on so that we don't place the obstacles there
	hasAlreadySteppedOn := make([][]bool, len(grid))
	for i := range hasAlreadySteppedOn {
		hasAlreadySteppedOn[i] = make([]bool, len(grid[0]))
	}

	markEntireLineAsTraversed(grid, realAndExtendedTraversal, i, j, dirSwitch[curDir][0]*-1, dirSwitch[curDir][1]*-1, curDir)
	// already standing on existing tile so start with 1
	for {
		// if tileTraversalHistory[i][j] == nil {
		// 	tileTraversalHistory[i][j] = make(map[int]bool)
		// }
		// tileTraversalHistory[i][j][curDir] = true
		// fmt.Println(i, j)
		hasAlreadySteppedOn[i][j] = true
		nextI, nextJ := i+dirSwitch[curDir][0], j+dirSwitch[curDir][1]
		if nextI < 0 || nextJ < 0 || nextI >= len(grid) || nextJ >= len(grid[0]) {
			break
		} else if grid[nextI][nextJ] == '#' { // turn right
			curDir = (curDir + 1) % 4
			markEntireLineAsTraversed(grid, realAndExtendedTraversal, i, j, dirSwitch[curDir][0]*-1, dirSwitch[curDir][1]*-1, curDir)
			// we do not move to next tile, instead we stay in the same tile and change direction
		} else if grid[nextI][nextJ] == '.' {

			if possiblyTraversed, exits := realAndExtendedTraversal[nextI][nextJ][(curDir+1)%4]; exits && possiblyTraversed {
				obstaclePosX, obstaclePosY := nextI+dirSwitch[curDir][0], nextJ+dirSwitch[curDir][1]
				if !hasAlreadySteppedOn[obstaclePosX][obstaclePosY] { // cannot place obstacle on the pos guard has already walked on
					// hasAlreadySteppedOn[obstaclePosX][obstaclePosY] = true
					obstacleCount++
					fmt.Println("obstacle pos", nextI+dirSwitch[curDir][0], nextJ+dirSwitch[curDir][1])
				}
			}
			i, j = nextI, nextJ
		}
	}
	fmt.Println("endpos ", i, j)
	return obstacleCount
}

func markEntireLineAsTraversed(grid [][]rune, tileTraversalHistory [][]map[int]bool, startRow int, startCol int, extendingDirX int, extendingDirY int, dirToRecord int) {
	// fmt.Printf("extending imaginary traversal start row %d, start col %d, extendingDirX %d, extendingDirY %d, dirToRecord %d\n\n", startRow, startCol, extendingDirX, extendingDirY, dirToRecord)
	i, j := startRow, startCol
	// tileTraversalHistory[i][j][dirToRecord] = true
	// go back ward
	for {
		if tileTraversalHistory[i][j] == nil {
			tileTraversalHistory[i][j] = make(map[int]bool)
		}
		tileTraversalHistory[i][j][dirToRecord] = true
		nextI, nextJ := i+extendingDirX, j+extendingDirY
		if nextI < 0 || nextJ < 0 || nextI >= len(grid) || nextJ >= len(grid[0]) || grid[nextI][nextJ] == '#' {
			break
		} else if grid[nextI][nextJ] == '.' {
			i, j = nextI, nextJ
		}
	}
	// go forward
	extendingDirX, extendingDirY = extendingDirX*-1, extendingDirY*-1
	i, j = startRow, startCol
	for {
		if tileTraversalHistory[i][j] == nil {
			tileTraversalHistory[i][j] = make(map[int]bool)
		}
		tileTraversalHistory[i][j][dirToRecord] = true
		nextI, nextJ := i+extendingDirX, j+extendingDirY
		if nextI < 0 || nextJ < 0 || nextI >= len(grid) || nextJ >= len(grid[0]) || grid[nextI][nextJ] == '#' {
			break
		} else if grid[nextI][nextJ] == '.' {
			i, j = nextI, nextJ
		}
	}
}
