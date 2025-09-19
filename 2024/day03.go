package main

import (
	"fmt"
	"regexp"
	"strings"
	"os"
	"log"
)

func readFileContent(filepath string) string {
    content, err := os.ReadFile(filepath)
    if err != nil {
        log.Fatal(err)
    }
    return string(content)
}

func part1(filepath string) {
    buffer := readFileContent("./input.txt")
	re := regexp.MustCompile(`mul\(\d+,\d+\)`)
	muls := re.FindAllString(buffer, -1)
	result := 0
	for _, mul := range muls {
		var int1, int2 int
		fmt.Sscanf(mul, "mul(%d,%d)", &int1, &int2)
		result += int1 * int2
	}
	fmt.Println(result)
}

func part2(filepath string) {
    buffer := readFileContent("./input.txt")
	re := regexp.MustCompile(`mul\(\d+,\d+\)|do\(\)|don't\(\)`)
	instructions := re.FindAllString(buffer, -1)
	result := 0
	enable := true
	for _, instruction := range instructions {
		if instruction == "do()" {
			enable = true
		} else if instruction == "don't()" {
			enable = false
		} else if enable == true && strings.HasPrefix(instruction, "mul") {
			var int1, int2 int
			fmt.Sscanf(instruction, "mul(%d,%d)", &int1, &int2)
			result += int1 * int2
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
