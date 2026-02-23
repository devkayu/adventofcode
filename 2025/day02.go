package main

import (
	"fmt"
	"log"
	"math/big"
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

func euclidianDiv(a int64, b int64) int64 {
	q := new(big.Int)
	r := new(big.Int)
	q, _ = q.DivMod(big.NewInt(a), big.NewInt(b), r)
	return q.Int64()
}

func part1(filepath string) {
	result := 0
	input := readFileContent(filepath)

	input = strings.ReplaceAll(input, "\n", "")
	ids := strings.Split(input, ",")
	for _, id := range ids {
		parts := strings.Split(id, "-")
		part1, _ := strconv.Atoi(parts[0])
		part2, _ := strconv.Atoi(parts[1])
		for i := part1; i < part2; i++ {
			curr := strconv.Itoa(i)
			if (len(curr) % 2 == 0) && curr[:euclidianDiv(int64(len(curr)), 2)] == curr[euclidianDiv(int64(len(curr)), 2):] {
				result += i
			}
		}
	}
	println(result)
}

func part2(filepath string) {
	result := 0
	input := readFileContent(filepath)

	input = strings.ReplaceAll(input, "\n", "")
	ids := strings.Split(input, ",")
	for _, id := range ids {
		parts := strings.Split(id, "-")
		part1, _ := strconv.Atoi(parts[0])
		part2, _ := strconv.Atoi(parts[1])
		for i := part1; i < part2; i++ {
			curr := strconv.Itoa(i)
			s := (curr + curr)[1 : len(curr+curr)-1]
			if strings.Contains(s, curr) == true {
				result += i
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
