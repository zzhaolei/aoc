package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func main() {
	f, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}

	line, _ := io.ReadAll(f)
	line = bytes.TrimSpace(line)

	ans1 := part1(line)
	fmt.Println("part1: ", ans1)
	ans2 := part2(line)
	fmt.Println("part2: ", ans2)
}

// roygbv
var base []byte = []byte{'r', 'o', 'y', 'g', 'b', 'v'}
var m = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func part1(line []byte) int {
	var ans int
	i := 0
	for _, v := range line {
		j := m[v]
		d := (j - i + 6) % 6
		if d == 0 {
			d = 6
		}
		ans += d
		i = j
	}
	return ans
}

func part2(line []byte) int {
	var count [6]int

	for _, v := range line {
		count[m[v]]++
	}

	var ans int
	current := 0

	for remaining := len(line); remaining > 0; remaining-- {
		for d := 6; d >= 1; d-- {
			next := (current + d) % 6

			if count[next] == 0 {
				continue
			}

			count[next]--
			ans += d
			current = next
			break
		}
	}

	return ans
}
