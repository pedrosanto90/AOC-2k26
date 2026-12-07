package day4

import (
	"fmt"
	"os"
	"strings"
)

func Run() {
	fmt.Println("Advent of Code - Day 4")

	data, err := os.ReadFile("inputs/day4.txt")
	if err != nil {
		panic(err)
	}

	// total := 0
	// for _, barcode := range strings.Fields(string(data)) {
	// 	total += minInstructions(barcode)
	// }
	barcode := strings.Join(strings.Fields(string(data)), "")
	fmt.Println(minInstructions(barcode))

	// fmt.Println(total)
}

func minInstructions(barcode string) int {
	for period := 1; period < len(barcode); period++ {
		instructions := make([]byte, period)
		compatible := true

		for i := 0; i < len(barcode); i++ {
			color := barcode[i]
			if color == '?' {
				continue
			}

			slot := i % period
			if instructions[slot] != 0 && instructions[slot] != color {
				compatible = false
				break
			}
			instructions[slot] = color
		}

		if compatible {
			return period
		}
	}

	return len(barcode)
}
