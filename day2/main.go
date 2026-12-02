package day2

import (
	"fmt"
	"os"
	"strings"
)

var WAYPOINTS string = "roygbv"
var _WAYPOINTS string = "rvbgyo"

func Run() {
	fileName := "inputs/day2.txt"
	fmt.Println("Advent of Code - Day 2")
	path := readFile(fileName)
	program := strings.TrimSpace(string(path))
	fmt.Println("Steps - Part 1:", countSteps(program))
	fmt.Println("Steps - Part 2:", countSteps(rearrange(program)))
}

func readFile(fileName string) []byte {
	path, err := os.ReadFile(fileName)
	if err != nil {
		panic(err)
	}

	return path
}

func countSteps(path string) int {
	position := 0 // O robô começa no vermelho.
	steps := 0

	for i := 0; i < len(path); i++ {
		target := path[i]
		for {
			position = (position + 1) % len(WAYPOINTS)
			steps++
			if WAYPOINTS[position] == target {
				break
			}
		}
	}

	return steps
}

func rearrange(path string) string {
	var program strings.Builder

	for _, color := range _WAYPOINTS {
		letter := string(color)
		count := strings.Count(path, letter)
		program.WriteString(strings.Repeat(letter, count))
	}

	return program.String()
}
