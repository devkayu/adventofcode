package main

import (
	"fmt"
	"os"
	"strconv"
)

func filepathToString(filepath string) string {
    content, err := os.ReadFile(filepath)
    if err != nil {
		panic(err)
    }
    return string(content)
}

func aoc(filepath string) {
	input := filepathToString(filepath)
	result := 0

	for i := 0; i < len(input); i++ {
		if input[i] == input[(i + (len(input) / 2)) % len(input)] {
			number, _ := strconv.Atoi(string(input[i]))
			result += number
		}
	}

	fmt.Println("Le résultat est :", result)
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("USAGE: go run <file> <input-file>")
	} else {
		aoc(os.Args[1])
	}
}
