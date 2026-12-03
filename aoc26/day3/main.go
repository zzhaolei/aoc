package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"sort"
)

func main() {
	f, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}
	reader := bufio.NewReader(f)

	// 	reader = bufio.NewReader(strings.NewReader(`#.#.#
	// .....
	// #.#.#
	// .....
	// #.#.#
	// `))

	var input [][]byte
	scan := bufio.NewScanner(reader)
	for scan.Scan() {
		line := bytes.Clone(scan.Bytes())
		input = append(input, line)
	}
	if err := scan.Err(); err != nil {
		panic(err)
	}

	ans1 := part1(input)
	fmt.Println("part1: ", ans1)
	ans2 := part2(input)
	fmt.Println("part2: ", ans2)
}

func part1(input [][]byte) int {
	var ans int

	m, n := len(input), len(input[0])
	for i := range m {
		for j := range n {
			if input[i][j] != '#' {
				continue
			}

			for k := 1; i+k < m && j+k < n; k++ {
				if input[i][j+k] == '#' && input[i+k][j] == '#' && input[i+k][j+k] == '#' {
					ans++
				}
			}
		}
	}
	return ans
}

type Point struct {
	x, y int
}

type Square [4]Point

func part2(input [][]byte) int {
	m, n := len(input), len(input[0])

	// 收集所有树的位置
	var points []Point
	for y := range m {
		for x := range n {
			if input[y][x] == '#' {
				points = append(points, Point{x, y})
			}
		}
	}

	exists := func(p Point) bool {
		return p.x >= 0 && p.x < n &&
			p.y >= 0 && p.y < m &&
			input[p.y][p.x] == '#'
	}

	// 对四个顶点排序，构造正方形的唯一标识
	seen := make(map[Square]struct{})

	for i, a := range points {
		for j := i + 1; j < len(points); j++ {
			b := points[j]

			dx := b.x - a.x
			dy := b.y - a.y

			// 尝试两个旋转方向
			for _, sign := range []int{1, -1} {
				c := Point{
					x: a.x - sign*dy,
					y: a.y + sign*dx,
				}
				d := Point{
					x: b.x - sign*dy,
					y: b.y + sign*dx,
				}

				if !exists(c) || !exists(d) {
					continue
				}

				// 将四个顶点按行、列排序
				square := Square{a, b, c, d}
				sort.Slice(square[:], func(i, j int) bool {
					if square[i].y != square[j].y {
						return square[i].y < square[j].y
					}
					return square[i].x < square[j].x
				})

				seen[square] = struct{}{}
			}
		}
	}

	return len(seen)
}
