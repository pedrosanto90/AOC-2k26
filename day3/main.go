package day3

import (
	"fmt"
	"os"
	"strings"
)

type Point struct {
	X, Y int
}

func countSquares(grid []string) int64 {
	height := len(grid)
	width := len(grid[0])

	var trees []Point

	for y, row := range grid {
		for x := 0; x < width; x++ {
			if row[x] == '#' {
				trees = append(trees, Point{x, y})
			}
		}
	}

	hasTree := func(x, y int) bool {
		return x >= 0 && x < width &&
			y >= 0 && y < height &&
			grid[y][x] == '#'
	}

	var count int64

	for _, a := range trees {
		for _, b := range trees {
			if a == b {
				continue
			}

			dx := b.X - a.X
			dy := b.Y - a.Y

			c := Point{b.X - dy, b.Y + dx}
			d := Point{a.X - dy, a.Y + dx}

			if hasTree(c.X, c.Y) &&
				hasTree(d.X, d.Y) {
				count++
			}
		}
	}

	return count / 4
}

func Run() {
	data, err := os.ReadFile("inputs/day3.txt")
	if err != nil {
		panic(err)
	}

	grid := strings.Fields(string(data))

	fmt.Println(countSquares(grid))
}
