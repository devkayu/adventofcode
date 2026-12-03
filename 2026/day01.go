package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type dict struct {
	Key int
	Value int
}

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
	lines := stringToLines(readFileContent(filepath))
	ids := map[int]int{}
	var ss []dict

	for _, line := range lines {
		id, _ := strconv.Atoi(line)
		ids[id] += 1
	}

	for k, v := range ids {
		ss = append(ss, dict{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})
	fmt.Println(ss[0].Key * ss[1].Key * ss[2].Key)
}

func part2(filepath string) {
	lines := stringToLines(readFileContent(filepath))
	ids := map[int]int{}
	var ss []dict

	for _, line := range lines {
		id, _ := strconv.Atoi(line)
		ids[id] += 1
	}

	for k, v := range ids {
		ss = append(ss, dict{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value < ss[j].Value
	})
	fmt.Println(ss[0].Key * ss[1].Key * ss[2].Key)
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("USAGE: go run <file> <input-file>")
	} else {
		part1(os.Args[1])
		part2(os.Args[1])
	}
}
