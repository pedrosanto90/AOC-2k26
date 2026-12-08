package main

import (
	"fmt"
	"os"
	"strings"

	"aoc/2k26/day1"
	"aoc/2k26/day2"
	"aoc/2k26/day3"
	"aoc/2k26/day4"
	"aoc/2k26/day5"
	"aoc/2k26/day6"
	"aoc/2k26/day7"
)

func main() {
	height := 13
	drawTree(height)
	day := cmdLineArgs()

	fmt.Println("#########################")
	fmt.Println("#                       #")
	fmt.Println("# Advent of Code - 2k26 #")
	fmt.Println("#                       #")
	fmt.Println("#########################")

	fmt.Println("\n\nAuthor: Pedro Santo @ 2026")

	if len(day) > 1 {
		switch day {
		case "day1":
			// these should call day1 function
			day1.Run()
		case "day2":
			day2.Run()
		case "day3":
			day3.Run()
		case "day4":
			day4.Run()
		case "day5":
			day5.Run()
		case "day6":
			day6.Run()
		case "day7":
			day7.Run()
		default:
			fmt.Println("Invalid Day")
		}
	} else {
		return
	}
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

func cmdLineArgs() string {
	if len(os.Args) < 2 {
		return ""
	} else {
		return os.Args[1]
	}
}
