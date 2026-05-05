package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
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
	games := stringToLines(readFileContent(filepath))
	var line []string
	var tmp []string
	result := 0
	gameID := 0
	red, blue, green := 0, 0, 0

	for _, game := range(games) {
		re := regexp.MustCompile("[;:]")
		line = re.Split(game, -1)
		fmt.Println(len(line))
		re = regexp.MustCompile("[ :]")
		tmp = re.Split(line[0], -1)
		fmt.Println(len(tmp))
		gameID, _ = strconv.Atoi(tmp[1])
		for j := 1; j < len(line); j++ {
			re = regexp.MustCompile("[ ,]")
			tmp = re.Split(line[j], -1)
			for k := 0; k < len(tmp); k += 2 {
				tmpBlue, _ := strconv.Atoi(tmp[k])
				tmpRed, _ := strconv.Atoi(tmp[k])
				tmpGreen, _ := strconv.Atoi(tmp[k])
				if strings.Compare("blue", tmp[k + 1]) == 0 && tmpBlue > blue {
					blue = tmpBlue
				}
				if strings.Compare("red", tmp[k + 1]) == 0 && tmpRed > red {
					red = tmpRed
				}
				if strings.Compare("green", tmp[k + 1]) == 0 && tmpGreen > green {
					green = tmpGreen
				}
			}
		}
		if (red <= 12 && green <= 13 && blue <= 14) {
			result += gameID
		}
		blue, green, red = 0, 0, 0
	}
	fmt.Println(result)
}

func part2(filepath string) {
	fmt.Println("Hello world")
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("USAGE: go run <file> <input-file>")
	} else {
		part1(os.Args[1])
		// part2(os.Args[1])
	}
}
