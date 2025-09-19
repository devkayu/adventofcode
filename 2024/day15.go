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

type Point struct {
	r, c int
	chr rune
}

type Position struct {
	X, Y int
}

var mapGrid [50][50 * 2]rune
var toMove [50*50*2]Point
var numToMove int

func getMazeAndInputs(file []string) (maze, inputs []string) {
	i := 0
	for {
		if file[i] == "" {
			break
		}
		maze = append(maze, file[i])
		i++
	}
	i++
	for {
		if i >= len(file) {
			break
		}
		inputs = append(inputs, file[i])
		i++
	}
	return
}

func findRobotPos(maze []string) (result Position) {
	for x, line := range maze {
		for y, char := range line {
			if char == '@' {
				return Position{x, y}
			}
		}
	}
	return Position{-1, -1}
}

func changePosition(maze []string, dir rune, robot *Position) []string {
    directions := map[rune]Position{
        '>': {0, 1}, '<': {0, -1}, '^': {-1, 0}, 'v': {1, 0},
    }

    move := directions[dir]
    next := Position{robot.X + move.X, robot.Y + move.Y}

    if maze[next.X][next.Y] == '#' {
        return maze
    }

    boxes := []Position{}
    for cursor := next; maze[cursor.X][cursor.Y] == 'O'; cursor.X, cursor.Y = cursor.X+move.X, cursor.Y+move.Y {
        boxes = append(boxes, cursor)
    }

    lastBox := next
    if len(boxes) > 0 {
        lastBox = boxes[len(boxes)-1]
        afterLastBox := Position{lastBox.X + move.X, lastBox.Y + move.Y}
        if maze[afterLastBox.X][afterLastBox.Y] != '.' {
            return maze
        }
    }

    for i := len(boxes) - 1; i >= 0; i-- {
        from := boxes[i]
        to := Position{from.X + move.X, from.Y + move.Y}
        maze = updateMaze(maze, from, to)
    }
    maze = updateMaze(maze, *robot, next)
    robot.X, robot.Y = next.X, next.Y
    return maze
}

func updateMaze(maze []string, from, to Position) []string {
    fromLine := []rune(maze[from.X])
    toLine := []rune(maze[to.X])

	if from.X == to.X {
		toLine[to.Y] = fromLine[from.Y]
		toLine[from.Y] = '.'
		maze[to.X] = string(toLine)
		} else {
		toLine[to.Y] = fromLine[from.Y]
		fromLine[from.Y] = '.'
		maze[from.X] = string(fromLine)
		maze[to.X] = string(toLine)
	}
    return maze
}

func includesPosition(r, c int) bool {
	for i := 0; i < numToMove; i++ {
		if r == toMove[i].r && c == toMove[i].c {
			return true
		}
	}
	return false
}

func getToMove(r, c int, direction rune) bool {
	if mapGrid[r][c] == '.' {
		return false
	}
	if mapGrid[r][c] == '#' {
		return true
	}
	if mapGrid[r][c] == ']' && (direction == '^' || direction == 'v') {
		c--
	}

	result := true
	switch direction {
	case 'v':
		if r+1 < 50-1 {
			if mapGrid[r][c] == '[' {
				result = getToMove(r+1, c, direction) || getToMove(r+1, c+1, direction)
			} else {
				result = getToMove(r+1, c, direction)
			}
		}
	case '^':
		if r-1 > 0 {
			if mapGrid[r][c] == '[' {
				result = getToMove(r-1, c, direction) || getToMove(r-1, c+1, direction)
			} else {
				result = getToMove(r-1, c, direction)
			}
		}
	case '>':
		if c+1 < 50*2-1 {
			result = getToMove(r, c+1, direction)
		}
	case '<':
		if c-1 > 0 {
			result = getToMove(r, c-1, direction)
		}
	}

	if !includesPosition(r, c) {
		toMove[numToMove] = Point{r, c, mapGrid[r][c]}
		numToMove++
	}

	if mapGrid[r][c] == '[' && (direction == '^' || direction == 'v') {
		if !includesPosition(r, c+1) {
			toMove[numToMove] = Point{r, c + 1, ']'}
			numToMove++
		}
	}

	return result
}

func part1(filepath string) {
	file := filepathToStringArray(filepath)
	maze, inputs := getMazeAndInputs(file)
	robot := findRobotPos(maze)

	for _, line := range inputs {
		for _, dir := range line {
			maze = changePosition(maze, dir, &robot)
		}
	}
	result := 0
	for x, line := range maze {
		for y, char := range line {
			if char == 'O' {
				result += 100 * x + y
			}
		}
	}
	fmt.Println(result)
}

func part2(filepath string) {
	file := filepathToStringArray(filepath)
	maze, inputs := getMazeAndInputs(file)
	rr, rc := 0, 0

	for r := 0; r < len(maze); r++ {
		for c := 0; c < len(maze[r]); c++ {
			if maze[r][c] == '@' {
				rr = r;
				rc = c*2;
				mapGrid[r][c*2] = '@'
				mapGrid[r][c*2+1] = '.'
			} else if maze[r][c] == 'O' {
				mapGrid[r][c*2] = '['
				mapGrid[r][c*2+1] = ']'
			} else {
				mapGrid[r][c*2] = rune(maze[r][c])
				mapGrid[r][c*2+1] = rune(maze[r][c])
			}
		}
	}
	for _, line := range inputs {
		for _, dir := range line {
			numToMove = 0
			blocked := getToMove(rr, rc, dir)
			if !blocked {
				switch dir {
				case 'v':
					rr++
				case '^':
					rr--
				case '>':
					rc++
				case '<':
					rc--
				}

				for i := 0; i < numToMove; i++ {
					mapGrid[toMove[i].r][toMove[i].c] = '.'
					switch dir {
					case 'v':
						mapGrid[toMove[i].r+1][toMove[i].c] = toMove[i].chr
					case '^':
						mapGrid[toMove[i].r-1][toMove[i].c] = toMove[i].chr
					case '>':
						mapGrid[toMove[i].r][toMove[i].c+1] = toMove[i].chr
					case '<':
						mapGrid[toMove[i].r][toMove[i].c-1] = toMove[i].chr
					}
				}
			}
		}
	}

	result := 0
	for r := 0; r < 50; r++ {
		for c := 0; c < 100; c++ {
			if mapGrid[r][c] == '[' {
				result += 100 * r + c
			}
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
