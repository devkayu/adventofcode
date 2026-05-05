package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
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

func sum(nums []int) int {
    total := 0
    for _, num := range nums {
        total += num
    }
    return total
}

func part1(filepath string) {
	lines := stringToLines(readFileContent(filepath))
	result := 0
	var splits []int

	for _, line := range(lines) {
		if strings.Contains(line, "S") {
			splits = make([]int, len(line))
			indexS := strings.Index(line, "S")
			splits[indexS] = 1
		}

		if strings.Contains(line, "^") {
			newSplits := make([]int, len(line))
			for i := 0; i < len(line); i++ {
				if line[i] == '^' {
					if i > 0 {
						newSplits[i - 1] += splits[i]
					}
					if i < len(line) - 1 {
						newSplits[i + 1] += splits[i]
					}
					if splits[i] > 0 {
						result++
					}
				} else {
					newSplits[i] += splits[i]
				}
			}
			splits = newSplits
		}
	}
	fmt.Println(result)
}

func part2(filepath string) {
	lines := stringToLines(readFileContent(filepath))
	var splits []int

	for _, line := range(lines) {
		if strings.Contains(line, "S") {
			splits = make([]int, len(line))
			indexS := strings.Index(line, "S")
			splits[indexS] = 1
		}

		if strings.Contains(line, "^") {
			newSplits := make([]int, len(line))
			for i := 0; i < len(line); i++ {
				if line[i] == '^' {
					if i > 0 {
						newSplits[i - 1] += splits[i]
					}
					if i < len(line) - 1 {
						newSplits[i + 1] += splits[i]
					}
				} else {
					newSplits[i] += splits[i]
				}
			}
			splits = newSplits
		}
	}
	
	fmt.Println(sum(splits))
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("USAGE: go run <file> <input-file>")
	} else {
		part1(os.Args[1])
		part2(os.Args[1])
	}
}
