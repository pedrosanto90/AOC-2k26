package main

import (
	"fmt"
	"strings"
)

func main() {
	height := 13
	drawTree(height)

	fmt.Println("#########################")
	fmt.Println("#                       #")
	fmt.Println("# Advent of Code - 2k26 #")
	fmt.Println("#                       #")
	fmt.Println("#########################")

	fmt.Println("\n\nAuthor: Pedro Santo @ 2026")
}

func drawTree(height int) {
	// draw a christmas tree
	for i := 0; i < height; i++ {
		spaces := strings.Repeat(" ", height-i-1)
		leaves := strings.Repeat("#", 2*i+1)

		fmt.Println(spaces + leaves)
	}

	for i := 0; i < 3; i++ {
		fmt.Println(strings.Repeat(" ", height-2) + "###")
	}
}
