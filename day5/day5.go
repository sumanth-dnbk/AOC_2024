package day5

import (
	"AOC_2024/day2day"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func NewSolver() day2day.Day {
	return Day5{}
}

type Day5 struct {
}

func (d Day5) ParseAndSolve(fileName string, part string) (string, error) {
	// Implement the logic to read and parse the input file
	pageOrderingRulesMap, pageNumbersToUpdate, err := parseInput(fileName)
	if err != nil {
		fmt.Println("Error reading input file: %v\n", err)
		return "", err
	}
	if strings.HasSuffix(fileName, "test.txt") {
		fmt.Println("Parsed input:", pageOrderingRulesMap, "\npageNumbers to update", pageNumbersToUpdate)
	}
	if part == "part1" {
		sum, _ := solvePart1(pageOrderingRulesMap, pageNumbersToUpdate)
		return strconv.Itoa(sum), nil
	}
	if part == "part2" {
		_, wronglyOrderedPageNumberSetIndexes := solvePart1(pageOrderingRulesMap, pageNumbersToUpdate)
		// topologicalOrdering := topologicalSort(pageOrderingRulesMap, pageNumbersToUpdate)
		return strconv.Itoa(int(solvePart2(pageOrderingRulesMap, pageNumbersToUpdate, wronglyOrderedPageNumberSetIndexes))), nil

	}
	return "", fmt.Errorf("invalid part specified: %s", part)
}

func parseInput(fileName string) (map[string][]string, [][]string, error) {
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
	pageOrderingRulesMap := make(map[string][]string)
	i := 0
	for ; rows[i] != ""; i++ {
		pageOrderRow := rows[i]
		pages := strings.Split(pageOrderRow, "|")
		first := pages[0]
		next := pages[1]
		if _, exists := pageOrderingRulesMap[first]; !exists {
			pageOrderingRulesMap[first] = make([]string, 0)
		}
		pageOrderingRulesMap[first] = append(pageOrderingRulesMap[first], next)
	}
	//reached empty line separator in between
	i++
	pageNumbersToUpdate := make([][]string, len(rows)-i)
	for j := 0; i < len(rows); i, j = i+1, j+1 {
		pageNumbersToUpdate[j] = strings.Split(rows[i], ",")
	}
	return pageOrderingRulesMap, pageNumbersToUpdate, nil
}

func solvePart1(pageOrderingRulesMap map[string][]string, pageNumbersToUpdate [][]string) (midSum int, wronglyOrderedPageNumberSetIndexes []int) {
	for pageNumbersSetIndex, pageNumbers := range pageNumbersToUpdate {

		// create pageNumber and its index value map for each page number
		pageNumberPosMap := make(map[string]int)
		for i, pageNumber := range pageNumbers {
			pageNumberPosMap[pageNumber] = i
		}

		// fmt.Println("pageNumbers Pos map", pageNumberPosMap)

		// for every page number in the pageNumbers to update row , use pageOrderingRules map to see what page numbers to come seconds
		// for that page number and see if the page number update list follows it
		isWrongOrdering := false
	outerloop:
		for _, pageNumber := range pageNumbers {
			primaryPageNoPos := pageNumberPosMap[pageNumber]
			for _, secondaryPageNumber := range pageOrderingRulesMap[pageNumber] {
				if secPageNoPos, exists := pageNumberPosMap[secondaryPageNumber]; exists && primaryPageNoPos > secPageNoPos {
					// fmt.Println("wrong order ", pageNumber, secondaryPageNumber)
					isWrongOrdering = true
					// fmt.Println("appending ", pageNumbersSetIndex)
					wronglyOrderedPageNumberSetIndexes = append(wronglyOrderedPageNumberSetIndexes, pageNumbersSetIndex)
					break outerloop
				}
			}
		}

		if !isWrongOrdering {
			val, err := strconv.Atoi(pageNumbers[len(pageNumbers)/2])
			if err != nil {
				fmt.Printf("Error converting string to int: %v\n", err)
				return 0, nil
			}
			midSum += val
		}
	}
	return midSum, wronglyOrderedPageNumberSetIndexes
}

func solvePart2(pageOrderingRulesMap map[string][]string, pageNumbersToUpdate [][]string, wronglyOrderedPageNumberSetIndexes []int) int {
	reversePageOrderingMap := createReversePageOrderingMap(pageOrderingRulesMap)
	// fmt.Println("page number sets indexes to correct", wronglyOrderedPageNumberSetIndexes)
	correctedPageNumberSets := make([][]string, len(wronglyOrderedPageNumberSetIndexes))
	for i, wronglyOrderedPageNumberSetIndex := range wronglyOrderedPageNumberSetIndexes {
		correctlyOrderedPageNumberSet := topologicalSort2(reversePageOrderingMap, pageNumbersToUpdate[wronglyOrderedPageNumberSetIndex])
		correctedPageNumberSets[i] = correctlyOrderedPageNumberSet
	}
	sum, _ := solvePart1(pageOrderingRulesMap, correctedPageNumberSets)
	return sum
}

// func solvePart2(pageOrderingRulesMap map[string][]string, pageNumbersToUpdate [][]string, wronglyOrderedPageNumberSetIndexes []int) int {
// 	topologicalOrderingIndexMap := make(map[string]int)
// 	for index, node := range topologicalOrdering {
// 		topologicalOrderingIndexMap[node] = index
// 	}
// 	// fmt.Println("page number sets indexes to correct", wronglyOrderedPageNumberSetIndexes)
// 	correctedPageNumberSets := make([][]string, len(wronglyOrderedPageNumberSetIndexes))
// 	for i, wronglyOrderedPageNumberSetIndex := range wronglyOrderedPageNumberSetIndexes {
// 		correctlyOrderedPageNumberSet := correctPageNumberSet(pageNumbersToUpdate[wronglyOrderedPageNumberSetIndex], topologicalOrderingIndexMap)
// 		correctedPageNumberSets[i] = correctlyOrderedPageNumberSet
// 	}
// 	sum, _ := solvePart1(pageOrderingRulesMap, correctedPageNumberSets)
// 	return sum
// }

// func correctPageNumberSet(pageNumberSetToCorrect []string, topologicalOrdering map[string]int) []string {
// 	// correctedPageNumberSet := make([]string, len(pageNumberSetToCorrect))
// 	fmt.Println("page number set to correct", pageNumberSetToCorrect)
// 	sort.Slice(pageNumberSetToCorrect, func(i int, j int) bool {
// 		// return topologicalOrdering[pageNumberSetToCorrect[i]] > topologicalOrdering[pageNumberSetToCorrect[j]]
// 		return pageNumberSetToCorrect[i] > pageNumberSetToCorrect[j]
// 	})
// 	fmt.Println("Corrected page number set", pageNumberSetToCorrect)
// 	// fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++++")
// 	return pageNumberSetToCorrect
// }

// func topologicalSort(pageOrderingRulesMap map[string][]string, pageNumbersToUpdate [][]string) (topologicalOrdering []string) {
// 	reversePageOrderingMap, pageDepCountMap := createReversePageOrderingMap(pageOrderingRulesMap)
// 	// fmt.Println("reverse page dep map", reversePageOrderingMap)
// 	var zeroDependentPageNos []string
// 	for pageNo, dependentCount := range pageDepCountMap {
// 		if dependentCount == 0 {
// 			zeroDependentPageNos = append(zeroDependentPageNos, pageNo)
// 		}
// 	}
// 	fmt.Println("Zero dep page nos", zeroDependentPageNos)
// 	fmt.Println("Zero dep page nos", pageDepCountMap, len(pageDepCountMap))
// 	for len(zeroDependentPageNos) != 0 {
// 		//remove first element from zerodependentPageNos
// 		zeroDependentPageNo := zeroDependentPageNos[0]
// 		zeroDependentPageNos = zeroDependentPageNos[1:]

// 		topologicalOrdering = append(topologicalOrdering, zeroDependentPageNo)

// 		// since this page no is removed from the graph , reduce the dependent count for all pages this was a dependent to
// 		wasDependentToPageNos := reversePageOrderingMap[zeroDependentPageNo]
// 		for wasDependentToPageNo := range wasDependentToPageNos {
// 			pageDepCountMap[wasDependentToPageNo]--
// 			if count := pageDepCountMap[wasDependentToPageNo]; count == 0 {
// 				zeroDependentPageNos = append(zeroDependentPageNos, wasDependentToPageNo)
// 			}
// 		}
// 		// }
// 	}
// 	fmt.Println("topologically sorted page nos", topologicalOrdering)
// 	return topologicalOrdering
// }

// PART1
// if you create a pageDependencyCount map based on for each page in incorrectOrderedPage set how many other pages are dependent on it. Then you just sort by placing
// if too many pages are dependent on it then it is at the start of the ordering and so on...

// PART2
// this is like topological sorting.  For each page in incorrenctlyOrderedPages find dependent count and then do topologicalSorting. This is local topological sorting
// instead of doing topological sorting on all the pages given in the input, we just do topological sorting separately for every incorrectly ordered set.
func topologicalSort2(reversePageOrderingMap map[string]map[string]bool, incorrectOrderedPages []string) []string {
	pageDepCountMap := make(map[string]int)
	for _, page := range incorrectOrderedPages {
		pageDepCountMap[page] = 0
	}
	for _, depPage := range incorrectOrderedPages {
		for _, primaryPage := range incorrectOrderedPages {
			if depPage == primaryPage {
				continue
			}
			if reversePageOrderingMap[depPage][primaryPage] {
				pageDepCountMap[primaryPage]++
			}
		}
	}

	//PART1
	// fmt.Println("page dep count", pageDepCountMap)
	// sort.Slice(incorrectOrderedPages, func(i int, j int) bool {
	// 	return pageDepCountMap[incorrectOrderedPages[i]] > pageDepCountMap[incorrectOrderedPages[j]]
	// })
	// fmt.Println("corrected order ", incorrectOrderedPages)
	// return incorrectOrderedPages

	// OR

	//PART 2
	var zeroDependentPageNos []string
	for pageNo, dependentCount := range pageDepCountMap {
		if dependentCount == 0 {
			zeroDependentPageNos = append(zeroDependentPageNos, pageNo)
		}
	}
	topologicalOrdering := make([]string, 0)
	fmt.Println("Zero dep page nos", zeroDependentPageNos)
	fmt.Println("Zero dep page nos", pageDepCountMap, len(pageDepCountMap))
	for len(zeroDependentPageNos) != 0 {
		//remove first element from zerodependentPageNos
		zeroDependentPageNo := zeroDependentPageNos[0]
		zeroDependentPageNos = zeroDependentPageNos[1:]

		topologicalOrdering = append(topologicalOrdering, zeroDependentPageNo)

		// since this page no is removed from the graph , reduce the dependent count for all pages this was a dependent to
		wasDependentToPageNos := reversePageOrderingMap[zeroDependentPageNo]
		for wasDependentToPageNo := range wasDependentToPageNos {
			pageDepCountMap[wasDependentToPageNo]--
			if count := pageDepCountMap[wasDependentToPageNo]; count == 0 {
				zeroDependentPageNos = append(zeroDependentPageNos, wasDependentToPageNo)
			}
		}
		// }
	}
	fmt.Println("topologically sorted page nos", topologicalOrdering)
	slices.Reverse(topologicalOrdering)
	return topologicalOrdering

}

func createReversePageOrderingMap(pageOrderingRulesMap map[string][]string) map[string]map[string]bool {
	reversePageOrderingMap := make(map[string]map[string]bool)
	// pageDepCountMap := make(map[string]int)
	for keyPage, depPages := range pageOrderingRulesMap {
		//updating dependent count for keyPage here since they might not be in dep pages
		// pageDepCountMap[keyPage] = len(depPages)
		for _, depPage := range depPages {
			// 	//update dependent count for depPages
			// 	if _, exists := pageDepCountMap[depPage]; !exists {
			// 		pageDepCountMap[depPage] = 0
			// 	}

			if _, exists := reversePageOrderingMap[depPage]; !exists {
				reversePageOrderingMap[depPage] = make(map[string]bool)
			}
			reversePageOrderingMap[depPage][keyPage] = true
		}
	}
	return reversePageOrderingMap
}
