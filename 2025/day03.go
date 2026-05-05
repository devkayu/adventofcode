package main

import (
	"bufio"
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

func euclidianDiv(a int, b int) int64 {
	q := new(big.Int)
	r := new(big.Int)
	q, _ = q.DivMod(big.NewInt(int64(a)), big.NewInt(int64(b)), r)
	return q.Int64()
}

func part1(filepath string) {
	lines := stringToLines(readFileContent(filepath))
	result := 0

	for _, line := range lines {
		line = strings.ReplaceAll(line, "\n", "")
		var batteries []int
		for _, c := range line {
			batteries = append(batteries, int(c - '0'))
		}
		joltage := 0
		for i := 0; i < len(batteries); i++ {
			if batteries[i] > int(euclidianDiv(joltage, 10)) && i < len(batteries) - 1 {
				joltage = batteries[i] * 10
			} else if batteries[i] > joltage % 10 {
				joltage -= joltage % 10
				joltage += batteries[i]
			}
		}
		result += joltage
	}
	println(result)
}

func part2(filepath string) {
	lines := stringToLines(readFileContent(filepath))
	result := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		var joltage []rune
		remove := len(line) - 12
		for _, battery := range line {
			for len(joltage) > 0 && remove > 0 && joltage[len(joltage) - 1] < battery {
				joltage = joltage[:len(joltage) - 1]
				remove--
			}
			joltage = append(joltage, battery)
		}
		joltage = joltage[:12]
		val, _ := strconv.Atoi(string(joltage))
		result += val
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
