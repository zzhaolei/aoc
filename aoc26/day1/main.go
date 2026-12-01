package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	f, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var input []int
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := scan.Text()
		result, _ := strconv.Atoi(line)
		input = append(input, result)
	}
	if err := scan.Err(); err != nil {
		panic(err)
	}

	ans1 := part1(input)
	fmt.Println("part1: ", ans1)
	ans2 := part2(input)
	fmt.Println("part2: ", ans2)
}

func part1(input []int) int {
	m := make(map[int]int)
	for _, v := range input {
		m[v]++
	}

	ms := make([][]int, 0, len(m))
	for k, v := range m {
		ms = append(ms, []int{k, v})
	}
	sort.Slice(ms, func(i, j int) bool {
		return ms[i][1] > ms[j][1]
	})

	var ans int = 1
	for _, v := range ms[:3] {
		ans *= v[0]
	}
	return ans
}

func part2(input []int) int {
	m := make(map[int]int)
	for _, v := range input {
		m[v]++
	}

	ms := make([][]int, 0, len(m))
	for k, v := range m {
		ms = append(ms, []int{k, v})
	}
	sort.Slice(ms, func(i, j int) bool {
		return ms[i][1] < ms[j][1]
	})

	var ans int = 1
	for _, v := range ms[:3] {
		ans *= v[0]
	}
	return ans
}
