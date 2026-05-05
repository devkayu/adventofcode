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

func part1(filepath string) {
	rawLines := stringToLines(readFileContent(filepath))
	var lines [][]string
	result := 0

	for _, line := range rawLines {
		parts := strings.Fields(line)
		if len(parts) > 0 {
			lines = append(lines, parts)
		}
	}

	numColumns := len(lines[0])
	lastRowIndex := len(lines) - 1
	for i := 0; i < numColumns; i++ {
		isMultiplication := lines[lastRowIndex][i] == "*"
		total := 0
		if isMultiplication {
			total = 1
		}
		for j := 0; j < lastRowIndex; j++ {
			val, _ := strconv.Atoi(lines[j][i])
			if isMultiplication {
				total *= val
			} else {
				total += val
			}
		}
		result += total
	}
	println(result)
}

func part2(filepath string) {
	lines := stringToLines(readFileContent(filepath))
	var spreadsheet [][]string
	var currentLine []string
	var operator string

	for i := 0; i < len(lines[0]); i++ {
		number := ""
		for j := 0; j < len(lines)-1; j++ {
			if i < len(lines[j]) && lines[j][i] != ' ' {
				number += string(lines[j][i])
			}
		}
		lastLine := lines[len(lines)-1]
		if i < len(lastLine) && lastLine[i] != ' ' {
			operator = string(lastLine[i])
		}
		if strings.TrimSpace(number) == "" || i == len(lines[0])-1 {
			if number != "" {
				currentLine = append(currentLine, number)
			}
			currentLine = append(currentLine, operator)
			spreadsheet = append(spreadsheet, currentLine)
			currentLine = []string{}
		} else {
			currentLine = append(currentLine, number)
		}
	}
	result := 0
	for _, column := range spreadsheet {
		if len(column) < 2 {
			continue
		}
		op := column[len(column)-1]
		var total int
		if op == "*" {
			total = 1
		} else {
			total = 0
		}
		for i := 0; i < len(column)-1; i++ {
			val, _ := strconv.Atoi(column[i])
			if op == "*" {
				total *= val
			} else {
				total += val
			}
		}
		result += total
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
