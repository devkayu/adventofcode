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

func part1(filepath string) {
	diagram := stringToLines(readFileContent(filepath))
	result := 0
	dirs := [][]int{{-1, -1},{-1, 0}, {-1, 1},{0, -1},{0, 1},{1, -1},{1, 0},{1, 1}}

	for x, line := range(diagram) {
		for y, _ := range(line) {
			if diagram[x][y] != '@' {
				continue;
			}
			adjacentRolls := 0
			for _, dir := range(dirs) {
				if x + dir[0] < 0 || x + dir[0] >= len(diagram) {
					continue;
				}
				if y + dir[1] < 0 || y + dir[1] >= len(diagram[x]) {
					continue;
				}
				if diagram[x + dir[0]][y + dir[1]] == '@' {
					adjacentRolls++
				}
			}
			if adjacentRolls < 4 {
				result++
			}
		}
	}
	println(result)
}

func part2(filepath string) {
	diagram := stringToLines(readFileContent(filepath))
	result := 0
	dirs := [][]int{{-1, -1},{-1, 0}, {-1, 1},{0, -1},{0, 1},{1, -1},{1, 0},{1, 1}}
	rollsFound := true

	for rollsFound == true {
		rollsFound = false
		for x := range(len(diagram)) {
			for y := range(len(diagram[x])) {
				if diagram[x][y] != '@' {
					continue;
				}
				adjacentRolls := 0
				for _, dir := range(dirs) {
					if x + dir[0] < 0 || x + dir[0] >= len(diagram) {
						continue
					}
					if y + dir[1] < 0 || y + dir[1] >= len(diagram[x]) {
						continue
					}
					if diagram[x + dir[0]][y + dir[1]] == '@' {
						adjacentRolls++
					}
				}
				if adjacentRolls < 4 {
					result++
					rollsFound = true
					diagram[x] = diagram[x][:y] + "." + diagram[x][y +1:]
				}
			}
		}
	}
	println(result)
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("USAGE: go run <file> <input-file>")
	} else {
		part1(os.Args[1])
		part2(os.Args[1])
	}
}
