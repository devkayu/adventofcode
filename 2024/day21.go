package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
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

type cacheKey struct {
	S string
	d int
}

type CachedLength struct {
	cache map[cacheKey]int
	mu    sync.Mutex
}

func NewCachedLength() *CachedLength {
	return &CachedLength{
		cache: make(map[cacheKey]int),
	}
}

func getPath(ss string) string {
	symbols := "789456123_0A<v>"
	ssSlice := []rune(ss)

	y, x := divmod(strings.Index(symbols, string(ssSlice[0])), 3)
	Y, X := divmod(strings.Index(symbols, string(ssSlice[1])), 3)

	var S strings.Builder
	for i := 0; i < X-x; i++ {
		S.WriteString(">")
	}
	for i := 0; i < Y-y; i++ {
		S.WriteString("v")
	}
	for i := 0; i < y-Y; i++ {
		S.WriteString("0")
	}
	for i := 0; i < x-X; i++ {
		S.WriteString("<")
	}

	if (y == 3 && X == 0) || (Y == 3 && x == 0) {
		return S.String()
	}

	runes := []rune(S.String())
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func (cl *CachedLength) getLength(S string, d int) int {
	key := cacheKey{S: S, d: d}

	cl.mu.Lock()
	if val, ok := cl.cache[key]; ok {
		cl.mu.Unlock()
		return val
	}
	cl.mu.Unlock()

	if d < 0 {
		return len(S) + 1
	}

	result := 0
	ss := zip("A"+S, S+"A")
	for _, s := range ss {
		result += cl.getLength(getPath(s), d-1)
	}

	cl.mu.Lock()
	cl.cache[key] = result
	cl.mu.Unlock()

	return result
}

func divmod(a, b int) (int, int) {
	return a / b, a % b
}

func zip(s1, s2 string) []string {
	var result []string
	for i := 0; i < len(s1) && i < len(s2); i++ {
		result = append(result, string(s1[i])+string(s2[i]))
	}
	return result
}

func part1(filepath string) {
	file := filepathToStringArray(filepath)
	result := 0
	cl := NewCachedLength()

	for _, line := range file {
		var val int
		fmt.Sscanf(line, "%dA", &val)
		result += val * cl.getLength(strconv.Itoa(val), 2)
	}
	fmt.Println(result)
}

func part2(filepath string) {
	file := filepathToStringArray(filepath)
	result := 0
	cl := NewCachedLength()

	for _, line := range file {
		var val int
		fmt.Sscanf(line, "%dA", &val)
		result += val * cl.getLength(strconv.Itoa(val), 25)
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
