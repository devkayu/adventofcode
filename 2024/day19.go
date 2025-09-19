package main

import (
	"fmt"
	"bufio"
	"strings"
	"os"
)

func filepathToStringArray(filepath string) []string {
	file, err := os.Open(filepath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return lines
}

func isPossible1(design string, patterns []string, memo map[string]bool) bool {
	if result, exists := memo[design]; exists {
		return result
	}
	if design == "" {
		return true
	}

	for _, pattern := range patterns {
		if strings.HasPrefix(design, pattern) {
			if isPossible1(design[len(pattern):], patterns, memo) {
				memo[design] = true
				return true
			}
		}
	}
	memo[design] = false
	return false
}

func isPossible2(design string, patterns []string, memo map[string]int) int {
	if result, exists := memo[design]; exists {
		return result
	}
	if design == "" {
		return 1
	}
	total := 0
	for _, pattern := range patterns {
		if strings.HasPrefix(design, pattern) {
			total += isPossible2(design[len(pattern):], patterns, memo)
		}
	}
	memo[design] = total
	return total
}

func part1(filepath string) {
	file := filepathToStringArray(filepath)
	patterns := strings.Split(file[0], ", ")
	memo := make(map[string]bool)
	result := 0
	for i := 2; i < len(file); i++ {
		if isPossible1(file[i], patterns, memo) {
			result++
		}
	}
	fmt.Println(result)
}

func part2(filepath string) {
	file := filepathToStringArray(filepath)
	patterns := strings.Split(file[0], ", ")
	memo := make(map[string]int)
	result := 0
	for i := 2; i < len(file); i++ {
		result += isPossible2(file[i], patterns, memo)
	}
	fmt.Println(result)
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("USAGE: go run <file> <input-file>")
	} else {
		part1(os.Args[1])
		part2(os.Args[1])
	}
}
