package main

import (
	"fmt"
	"os"
)

func part1(filepath string) {
	fmt.Println("Hello world")
}

func part2(filepath string) {
	fmt.Println("Hello world")
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("USAGE: go run <file> <input-file>")
	} else {
		part1(os.Args[1])
		part2(os.Args[1])
	}
}
