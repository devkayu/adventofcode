package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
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

func generateArray() []int {
	var array []int

	for i := range 100 {
		array = append(array, i)
	}
	return array
}

func part1(filepath string) {
	lines := stringToLines(readFileContent(filepath))
	numbers := generateArray()
	result := 0
	currDist := 50

	for _, line := range lines {
		dir := -1
		if line[0] == 'R' {
			dir = +1
		}
		dist, _ := strconv.Atoi(line[1:])
		if (currDist + (dist * dir)) % len(numbers) < 0 {
			currDist = numbers[len(numbers) + ((currDist + (dist * dir)) % len(numbers))]
		} else {
			currDist = numbers[(currDist + (dist * dir)) % len(numbers)]
		}
		if currDist == 0 {
			result += 1
		}
	}
	println(result)
}

func part2(filepath string) {
	lines := stringToLines(readFileContent(filepath))
	result := 0
	currDist := 50
	var distances []int

	for _, line := range lines {
		dir := -1
		if line[0] == 'R' {
			dir = +1
		}
		dist, _ := strconv.Atoi(line[1:])
		for range dist {
			distances = append(distances, dir)
		}
	}
	for _, dist := range distances {
		currDist += dist
		if currDist % 100 == 0 {
			result++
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
