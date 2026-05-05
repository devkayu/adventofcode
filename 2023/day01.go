package main

import (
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

var digits = []string{
	"one",
	"two",
	"three",
	"four",
	"five",
	"six",
	"seven",
	"eight",
	"nine",
}

func checkForDigit(str string, i int) int {
	for index, digit := range digits {
		if strings.HasPrefix(str[i:], digit) {
			return index + 1
		}
	}
	return -1
}

func part1(filepath string) {
	content := readFileContent(filepath)
	result := 0
	tmp := 0

	for _, char := range content {
		if char >= '0' && char <= '9' && tmp < 10 {
			tmp = (int(char) - '0') * 10
		}
		if char >= '0' && char <= '9' && tmp >= 10 {
			tmp -= (tmp % 10)
			tmp += int(char) - '0'
		}
		if char == '\n' {
			result += tmp
			tmp = 0
		}
	}
	fmt.Println(result)
}

func part2(filepath string) {
	content := readFileContent(filepath)
	result := 0
	tmp := 0

	for i, char := range content {
		if tmp < 10 {
			if char >= '0' && char <= '9' {
				tmp = (int(char) - '0') * 10
				tmp += int(char) - '0'
			} else if checkForDigit(content, i) != -1 {
				tmp = checkForDigit(content, i) * 10
				tmp += checkForDigit(content, i)
			}
		} else {
			if char >= '0' && char <= '9' {
				tmp -= (tmp % 10)
				tmp += int(char) - '0'
			} else if checkForDigit(content, i) != -1 {
				tmp -= (tmp % 10)
				tmp += checkForDigit(content, i)
			}
		}
		if char == '\n' || i == len(content)-1 {
			result += tmp
			tmp = 0
		}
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
