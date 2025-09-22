package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func filepathToStringArray(filepath string) []string {
	file, err := os.Open(filepath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return lines
}

func appendWithoutDuplicate(array [][]string, toAppend []string) [][]string {
	sort.Slice(toAppend, func(i, j int) bool {
		return strings.Compare(toAppend[i], toAppend[j]) < 0
	})

	for _, line := range array {
		if line[0] == toAppend[0] && line[1] == toAppend[1] && line[2] == toAppend[2] {
			return array
		}
	}
	return append(array, toAppend)
}

func findStringInArray(array []string, toSearch string) bool {
	for _, tmp := range array {
		if tmp == toSearch {
			return true
		}
	}
	return false
}

func part1(filepath string) {
	file := filepathToStringArray(filepath)
	connections := make(map[string][]string)
	threeComputersConnections := [][]string{}

	for _, line := range file {
		computers := strings.Split(line, "-")
		connections[computers[0]] = append(connections[computers[0]], computers[1])
		connections[computers[1]] = append(connections[computers[1]], computers[0])
	}
	for computer1, connectedComputers := range connections {
		for _, computer2 := range connectedComputers {
			for _, computer3 := range connections[computer2] {
				for _, toCheck := range connections[computer3] {
					if toCheck == computer1 {
						threeComputersConnections = appendWithoutDuplicate(threeComputersConnections, []string{computer1, computer2, computer3})
					}
				}
			}
		}
	}

	total := 0
	for _, interconnectedComputers := range threeComputersConnections {
		for _, computer := range interconnectedComputers {
			if computer[0] == 't' {
				total++
				break
			}
		}
	}
	fmt.Println(total)
}

func part2(filepath string) {
	file := filepathToStringArray(filepath)
	connections := make(map[string][]string)

	for _, line := range file {
		computers := strings.Split(line, "-")
		connections[computers[0]] = append(connections[computers[0]], computers[1])
		connections[computers[1]] = append(connections[computers[1]], computers[0])
	}
	largestNetwork := []string{}
	for computer1, computers := range connections {
		for computer2 := range computers {
			network := []string{}
			network = append(network, computer1)
			network = append(network, computers[computer2])
			for computer3 := computer2 + 1; computer3 < len(computers); computer3++ {
				included := true
				for _, toSearch := range network {
					if !findStringInArray(connections[toSearch], computers[computer3]) {
						included = false
						break
					}
				}
				if included {
					network = append(network, computers[computer3])
				}
			}
			if len(network) > len(largestNetwork) {
				largestNetwork = network
			}
		}
	}
	sort.Slice(largestNetwork, func(i, j int) bool {
		return strings.Compare(largestNetwork[i], largestNetwork[j]) < 0
	})
	fmt.Println(strings.Join(largestNetwork, ","))
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("USAGE: go run <file> <input-file>")
	} else {
		// part1(os.Args[1])
		part2(os.Args[1])
	}
}
