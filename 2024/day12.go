package main

import (
	"bufio"
	"fmt"
	"os"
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

type Position struct {
	X, Y int
}

func getAreaAndPerimeter(file []string, x, y, rows, cols int, region byte, checked [][]bool) (area, perimeter int) {
	if x < 0 || y < 0 || x >= rows || y >= cols || file[x][y] != region {
		return 0, 1
	}
	if checked[x][y] {
		return 0, 0
	}
	checked[x][y] = true
	area = 1
	perimeter = 0
	directions := []Position{
		{-1, 0},{1, 0},{0, -1},{0, 1},
	}
	for _, dir := range directions {
		da, dp := getAreaAndPerimeter(file, x + dir.X, y + dir.Y, rows, cols, region, checked)
		area += da
		perimeter += dp
	}
	return
}

func isPosInBounds(rows, cols, posX, posY int) bool {
	if (posX < 0 || posX >= rows) {
		return false
	}
	if (posY < 0 || posY >= cols) {
		return false
	}
	return true
}

func checkForCorners(p Position, file []string, target byte, rows, cols int) int {
	nc := 0

	if ((!isPosInBounds(rows, cols, p.X + 1, p.Y) || file[p.X + 1][p.Y] != target) && (!isPosInBounds(rows, cols, p.X, p.Y + 1) || file[p.X][p.Y + 1] != target)) {
		nc++
	}
	if ((!isPosInBounds(rows, cols, p.X + 1, p.Y) || file[p.X + 1][p.Y] != target) && (!isPosInBounds(rows, cols, p.X, p.Y - 1) || file[p.X][p.Y - 1] != target)) {
		nc++
	}
	if ((!isPosInBounds(rows, cols, p.X - 1, p.Y) || file[p.X - 1][p.Y] != target) && (!isPosInBounds(rows, cols, p.X, p.Y + 1) || file[p.X][p.Y + 1] != target)) {
		nc++
	}
	if ((!isPosInBounds(rows, cols, p.X - 1, p.Y) || file[p.X - 1][p.Y] != target) && (!isPosInBounds(rows, cols, p.X, p.Y - 1) || file[p.X][p.Y - 1] != target)) {
		nc++
	}

	if ((isPosInBounds(rows, cols, p.X + 1, p.Y) && file[p.X + 1][p.Y] == target) && (isPosInBounds(rows, cols, p.X, p.Y + 1) && file[p.X][p.Y + 1] == target) && (!isPosInBounds(rows, cols, p.X + 1, p.Y + 1) || file[p.X + 1][p.Y + 1] != target)) {
		nc++
	}
	if ((isPosInBounds(rows, cols, p.X + 1, p.Y) && file[p.X + 1][p.Y] == target) && (isPosInBounds(rows, cols, p.X, p.Y - 1) && file[p.X][p.Y - 1] == target) && (!isPosInBounds(rows, cols, p.X + 1, p.Y - 1) || file[p.X + 1][p.Y - 1] != target)) {
		nc++
	}
	if ((isPosInBounds(rows, cols, p.X - 1, p.Y) && file[p.X - 1][p.Y] == target) && (isPosInBounds(rows, cols, p.X, p.Y + 1) && file[p.X][p.Y + 1] == target) && (!isPosInBounds(rows, cols, p.X - 1, p.Y + 1) || file[p.X - 1][p.Y + 1] != target)) {
		nc++
	}
	if ((isPosInBounds(rows, cols, p.X - 1, p.Y) && file[p.X - 1][p.Y] == target) && (isPosInBounds(rows, cols, p.X, p.Y - 1) && file[p.X][p.Y - 1] == target) && (!isPosInBounds(rows, cols, p.X - 1, p.Y - 1) || file[p.X - 1][p.Y - 1] != target)) {
		nc++
	}

	return nc
}

func getSides(file []string, rows, cols, indexX, indexY int, visited map[Position]bool, target byte) (sides int) {
	directions := []Position{
		{0, -1}, {-1, 0}, {0, 1}, {1, 0},
	}

	start := Position{indexX, indexY}
	var q []Position
	q = append(q, start)
	area := 0
	corners := 0
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		if visited[Position{p.X, p.Y}] {
			continue
		}
		visited[Position{p.X, p.Y}] = true
		area++
		corners += checkForCorners(p, file, target, rows, cols)
		for _, direction := range directions {
			next := Position{p.X + direction.X, p.Y + direction.Y}
			if (!isPosInBounds(rows, cols, next.X, next.Y) || file[next.X][next.Y] != target) {
				continue
			}
			if (isPosInBounds(rows, cols, next.X, next.Y) && file[next.X][next.Y] == target && !visited[Position{next.X, next.Y}]) {
				q = append(q, next)
			}
		}
	}

	return area * corners
}

func getArea(file []string, x, y, rows, cols int, region byte, checked [][]bool, cases map[Position]bool) (area int) {
	if x < 0 || y < 0 || x >= rows || y >= cols || file[x][y] != region {
		return 0
	}
	if checked[x][y] {
		return 0
	}
	checked[x][y] = true
	cases[Position{x, y}] = true
	area = 1
	directions := []Position{
		{-1, 0},{1, 0},{0, -1},{0, 1},
	}
	for _, dir := range directions {
		area += getArea(file, x + dir.X, y + dir.Y, rows, cols, region, checked, cases)
	}
	return
}

func part1(filepath string) {
	file := filepathToStringArray(filepath)

	rows := len(file)
	cols := len(file[0])
	checked := make([][]bool, rows)
	for i := range checked {
		checked[i] = make([]bool, cols)
	}
	result := 0
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if !checked[i][j] {
				area, perimeter := getAreaAndPerimeter(file, i, j, rows, cols, file[i][j], checked)
				result += area * perimeter
			}
		}
	}
	fmt.Println(result)
}

func part2(filepath string) {
	file := filepathToStringArray(filepath)

	rows := len(file)
	cols := len(file[0])
	visited := make(map[Position]bool)
	result := 0
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if (visited[Position{i, j}]) {
				continue
			}
			if !isPosInBounds(rows, cols, i, j) {
				continue
			}
			cost := getSides(file, rows, cols, i, j, visited, byte(file[i][j]))
			result += cost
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
