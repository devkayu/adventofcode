package main

import (
	"fmt"
	"log"
	"os"
)

func readFileContent(filepath string) string {
	content, err := os.ReadFile(filepath)
	if err != nil {
		log.Fatal(err)
	}
	return string(content)
}

func getDistance(total int, color byte) int {
	waypoints := "roygbv"
	distance := 0

	for {
		distance += 1
		if color == waypoints[(total+distance)%6] {
			break
		}
	}
	return distance
}

func part1(filepath string) {
	input := readFileContent(filepath)
	waypoints := "roygbv"
	distance := 0

	for _, next := range input {
		for {
			distance += 1
			if byte(next) == waypoints[distance%6] {
				break
			}
		}
	}
	fmt.Println(distance)
}

func part2(filepath string) {
	input := readFileContent(filepath)
	distance := 0
	colors := map[byte]int{}

	for _, color := range input {
		colors[byte(color)] += 1
	}

	for i := 0; i < len(input); i++ {
		var bestColor byte
		bestDistance := 0
		for color := range colors {
			currDistance := getDistance(distance, color)
			if currDistance > bestDistance {
				bestColor = color
				bestDistance = currDistance
			}
		}
		colors[bestColor] -= 1
		if colors[bestColor] <= 0 {
			delete(colors, bestColor)
		}
		distance += bestDistance
	}

	fmt.Println(distance)
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("USAGE: go run <file> <input-file>")
	} else {
		part1(os.Args[1])
		part2(os.Args[1])
	}
}
