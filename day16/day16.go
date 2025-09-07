package day16

import (
	"AOC_2024/day2day"
	"fmt"
	"math"
	"os"
	"strings"
)

func NewSolver() day2day.Day {
	return Day16{}
}

type Day16 struct {
}

func (d Day16) ParseAndSolve(fileName string, part string) (string, error) {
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
		finalScore = solvePart1(grid)
		fmt.Println("final score is ", finalScore)
		if dfs(grid, sx, sy, right, 0) {
			bestSeat[fmt.Sprintf("%d,%d", sx, sy)] = true
		}
		// displayBestSeats(grid, bestSeat)
		return fmt.Sprint(len(bestSeat)), nil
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
	grid := make([][]rune, 0)
	for len(rows) != 0 {
		grid = append(grid, []rune(rows[0]))
		rows = rows[1:]
	}

	return grid, nil
}

type pointInfo struct {
	x, y        int
	dir         direction
	curDirScore int
}

type direction int

const (
	top direction = iota
	bottom
	left
	right
)

var pointDirScoreMap = make(map[string]int)
var bestSeat = make(map[string]bool)
var sx, sy, ex, ey int
var (
	xDirs = [4]int{-1, 1, 0, 0}
	yDirs = [4]int{0, 0, -1, 1}
)
var finalScore = 0

// xDirs, yDirs := [4]int{-1, 1, 0, 0}, [4]int{0, 0, -1, 1}

func dfs(grid [][]rune, x, y int, dir direction, curDirScore int) bool {
	// fmt.Println(x, y, dir, curDirScore)
	if optimalScore := pointDirScoreMap[getPointKey(x, y, dir)]; optimalScore < curDirScore {
		return false
	}
	if x == ex && y == ey {

		if curDirScore == finalScore {
			bestSeat[fmt.Sprintf("%d,%d", x, y)] = true
			return true
		} else {
			return false
		}
	}
	isBestSeat := false
	//same dir
	nx, ny := x+xDirs[dir], y+yDirs[dir]
	if grid[nx][ny] == '.' {
		curNewScore := curDirScore + 1
		if dfs(grid, nx, ny, dir, curNewScore) {
			bestSeat[fmt.Sprintf("%d,%d", nx, ny)] = true
			isBestSeat = true
		}
	}

	var perpDirs [2]int
	if dir == 0 || dir == 1 {
		perpDirs = [2]int{2, 3}
	} else {
		perpDirs = [2]int{0, 1}
	}

	for _, perpDir := range perpDirs {
		nx, ny = x+xDirs[perpDir], y+yDirs[perpDir]
		if grid[nx][ny] == '.' {
			curNewScore := curDirScore + 1000 + 1
			if dfs(grid, nx, ny, direction(perpDir), curNewScore) {
				bestSeat[fmt.Sprintf("%d,%d", nx, ny)] = true
				isBestSeat = true
			}
		}
	}
	return isBestSeat
}

func solvePart1(grid [][]rune) (minScore int) {
	// pointDirScoreMap := make(map[string]int)

	for i := range len(grid) {
		for j := range len(grid[0]) {
			if grid[i][j] == 'S' {
				sx, sy = i, j
				grid[i][j] = '.'
			}
			if grid[i][j] == 'E' {
				ex, ey = i, j
				grid[i][j] = '.'
			}
		}
	}

	q := make([]pointInfo, 0)
	q = append(q, pointInfo{sx, sy, right, 0})
	pointDirScoreMap[getPointKey(sx, sy, right)] = 0
	for len(q) != 0 {
		// displayProgress(grid, pointDirScoreMap)
		point := q[0]
		q = q[1:]
		x, y, dir, curDirScore := point.x, point.y, point.dir, point.curDirScore
		if x == ex && y == ey {
			fmt.Println("cur score ", curDirScore)
		}
		// fmt.Println()
		// fmt.Println("cur point ", x, y)
		//same dir
		nx, ny := x+xDirs[dir], y+yDirs[dir]
		if grid[nx][ny] == '.' {
			curNewScore := curDirScore + 1
			if _, exists := pointDirScoreMap[getPointKey(nx, ny, dir)]; !exists {
				pointDirScoreMap[getPointKey(nx, ny, dir)] = math.MaxInt
			}
			existingScore := pointDirScoreMap[getPointKey(nx, ny, dir)]
			if existingScore > curNewScore {
				pointDirScoreMap[getPointKey(nx, ny, dir)] = curNewScore
				q = append(q, pointInfo{nx, ny, dir, curNewScore})
				// fmt.Println("Same dir point ", nx, ny, dir, curNewScore)
			}
		}
		//perpendicular neighbors
		var perpDirs [2]int
		if dir == 0 || dir == 1 {
			perpDirs = [2]int{2, 3}
		} else {
			perpDirs = [2]int{0, 1}
		}

		for _, perpDir := range perpDirs {
			nx, ny = x+xDirs[perpDir], y+yDirs[perpDir]
			if grid[nx][ny] == '.' {
				curNewScore := curDirScore + 1000 + 1
				pointKey := getPointKey(nx, ny, direction(perpDir))
				if _, exists := pointDirScoreMap[pointKey]; !exists {
					pointDirScoreMap[pointKey] = math.MaxInt
				}
				existingScore := pointDirScoreMap[pointKey]
				if existingScore > curNewScore {
					pointDirScoreMap[pointKey] = curNewScore
					q = append(q, pointInfo{nx, ny, direction(perpDir), curNewScore})
					// fmt.Println("Perpendicular point ", nx, ny, dir, curNewScore)
				}
			}
		}
		// time.Sleep(100 * time.Millisecond)
	}
	minScore = math.MaxInt
	// iterate all directions for endpoint and find the min score
	for i := range 4 {
		if score, exists := pointDirScoreMap[getPointKey(ex, ey, direction(i))]; exists {
			minScore = min(minScore, score)
		}
	}
	return
}

func getPointKey(x int, y int, dir direction) string {
	return fmt.Sprintf("%d,%d,%d", x, y, dir)
}

func displayProgress(grid [][]rune, pointScoreMap map[string]int) {
	for i := range len(grid) {
		for j := range len(grid[0]) {
			if grid[i][j] == '.' {
				hasScore := false
				for k := range 4 {
					if _, exists := pointScoreMap[getPointKey(i, j, direction(k))]; exists {
						switch k {
						// just being greedy and displaying which direction has the score , hence the directions might not be accurate
						case 0:
							fmt.Print("^")
						case 1:
							fmt.Print("v")
						case 2:
							fmt.Print("<")
						case 3:
							fmt.Print(">")
						}
						hasScore = true
						break
					}
				}
				if !hasScore {
					fmt.Print(".")
				}
			} else {
				fmt.Printf("%c", grid[i][j])
			}
		}
		fmt.Println()
	}
	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++")
}

func displayBestSeats(grid [][]rune, bestSeats map[string]bool) {
	for i := range len(grid) {
		for j := range len(grid[0]) {
			if grid[i][j] == '.' {
				if _, exists := bestSeats[fmt.Sprintf("%d,%d", i, j)]; exists {
					fmt.Printf("O ")
				} else {
					fmt.Printf("%c ", grid[i][j])
				}
			} else {
				fmt.Printf("%c ", grid[i][j])
			}
		}
		fmt.Println()
	}

}
