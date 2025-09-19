package main

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"bufio"
	"os"
)

func readFileContent(filepath string) string {
    content, err := os.ReadFile(filepath)
    if err != nil {
        log.Fatal(err)
    }
    return string(content)
}

func stringToLines(content string) []string {
    var lines []string
    scanner := bufio.NewScanner(strings.NewReader(content))

    for scanner.Scan() {
        lines = append(lines, scanner.Text())
    }
    if err := scanner.Err(); err != nil {
        log.Fatal(err)
    }
    return lines
}

func part1(filepath string) {
	lists := stringToLines(readFileContent("./input.txt"))
	leftList := []int{}
	rightList := []int{}
	sumSmallestDistances := 0

	for _, numbers := range lists {
		value := 0
		parts := strings.Split(numbers, "   ")
		fmt.Sscanf(parts[0], "%d", &value)
		leftList = append(leftList, value)
		fmt.Sscanf(parts[1], "%d", &value)
		rightList = append(rightList, value)
	}
	sort.Ints(leftList)
	sort.Ints(rightList)
	for i := 0; i < len(leftList); i++ {
		sumSmallestDistances += max(leftList[i], rightList[i]) - min(leftList[i], rightList[i])
	}
	fmt.Println(sumSmallestDistances)
}

func part2(filepath string) {
	lists := stringToLines(readFileContent("./input.txt"))
	leftList := []int{}
	rightList := map[int]int{}
	sumSimilarityScore := 0

	for _, numbers := range lists {
		value := 0
		parts := strings.Split(numbers, "   ")
		fmt.Sscanf(parts[0], "%d", &value)
		leftList = append(leftList, value)
		fmt.Sscanf(parts[1], "%d", &value)
		rightList[value] += 1
	}
	for i := 0; i < len(leftList); i++ {
		sumSimilarityScore += leftList[i] * rightList[leftList[i]]
	}
	fmt.Println(sumSimilarityScore)
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("USAGE: go run <file> <input-file>")
	} else {
		part1(os.Args[1])
		part2(os.Args[1])
	}
}
