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
	lines := stringToLines(readFileContent(filepath))
	result := 0
	availableIDs := false
	var ingredients [][]int

	for _, line := range(lines) {
		line = strings.TrimSpace(line)
		if line == "" {
			availableIDs = true
			continue
		}
		if availableIDs {
			for _, ingredient := range(ingredients) {
				val, _ := strconv.Atoi(line)
				if val >= ingredient[0] && val <= ingredient[1] {
					result++
					break;
				}
			}
		} else {
			ids := strings.Split(line, "-")
			val1, _ := strconv.Atoi(ids[0])
			val2, _ := strconv.Atoi(ids[1])
			ingredients = append(ingredients, []int{val1, val2})
		}
	}
	println(result)
}

func part2(filepath string) {
	lines := stringToLines(readFileContent(filepath))
	result := 0
	var ids [][]int

	for _, line := range(lines) {
		line = strings.TrimSpace(line)
		if line == "" {
			break
		} else {
			parsed := strings.Split(line, "-")
			val1, _ := strconv.Atoi(parsed[0])
			val2, _ := strconv.Atoi(parsed[1])
			ids = append(ids, []int{val1, val2})
		}
	}
    merge := true
    for merge {
        merge = false
        var newIds [][]int
        for _, i := range ids {
            for _, j := range ids {
                if &i[0] == &j[0] { 
                    continue
                }
                if j[0] <= i[0] && i[0] <= j[1] {
                    if i[0] != j[0] {
                        merge = true
                        i[0] = j[0]
                    }
                }
                if j[0] <= i[1] && i[1] <= j[1] {
                    if i[1] != j[1] {
                        merge = true
                        i[1] = j[1]
                    }
                }
            }
            exists := false
            for _, n := range newIds {
                if n[0] == i[0] && n[1] == i[1] {
                    exists = true
                    break
                }
            }
            if !exists {
                newIds = append(newIds, i)
            }
        }
        ids = newIds
    }
	for _, id := range ids {
        result += id[1] - id[0] + 1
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
