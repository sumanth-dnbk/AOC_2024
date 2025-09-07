package main

import (
	"AOC_2024/day1"
	"AOC_2024/day10"
	"AOC_2024/day11"
	"AOC_2024/day12"
	"AOC_2024/day13"
	"AOC_2024/day14"
	"AOC_2024/day15"
	"AOC_2024/day16"
	"AOC_2024/day17"
	"AOC_2024/day2"
	"AOC_2024/day2day"
	"AOC_2024/day3"
	"AOC_2024/day4"
	"AOC_2024/day5"
	"AOC_2024/day6"
	"AOC_2024/day7"
	"AOC_2024/day8"
	"AOC_2024/day9"
	"fmt"
	"os"
)

func main() {

	args := os.Args[1:]
	if len(args) != 3 {
		fmt.Errorf("Usage: <dayX> <partY> <inputFileName> \n")
		os.Exit(1)
	}
	day := args[0]
	part := args[1]
	inputFileName := args[2]

	filePath := fmt.Sprintf("day%s/%s", day, inputFileName)
	fmt.Println("Running:", "Day", day, "Part", part, "with input from ", filePath)
	var result string
	var err error
	var daySolver day2day.Day

	switch day {
	case "1":
		daySolver = day1.NewSolver()
	case "2":
		daySolver = day2.NewSolver()
	case "3":
		daySolver = day3.NewSolver()
	case "4":
		daySolver = day4.NewSolver()
	case "5":
		daySolver = day5.NewSolver()
	case "6":
		daySolver = day6.NewSolver()
	case "7":
		daySolver = day7.NewSolver()
	case "8":
		daySolver = day8.NewSolver()
	case "9":
		daySolver = day9.NewSolver()
	case "10":
		daySolver = day10.NewSolver()
	case "11":
		daySolver = day11.NewSolver()
	case "12":
		daySolver = day12.NewSolver()
	case "13":
		daySolver = day13.NewSolver()
	case "14":
		daySolver = day14.NewSolver()
	case "15":
		daySolver = day15.NewSolver()
	case "16":
		daySolver = day16.NewSolver()
	case "17":
		daySolver = day17.NewSolver()

		// case "3":
		// 	Day3(part, input)
		// case "4":
		// 	Day4(part, input)
		// case "5":
		// 	Day5(part, input)
		// case "6":
		// 	Day6(part, input)
	}

	result, err = daySolver.ParseAndSolve(filePath, part)
	if err != nil {
		fmt.Println("Error solving", "Day", day, "Part", part, "Err", err)
		os.Exit(1)
	}
	fmt.Println("", "Day", day, "Part", part, "Type", inputFileName, "Result", result)

}
