package day5

import (
	"fmt"
	"math/big"
	"os"
	"strings"
)

func Run() {
	fmt.Println("Advent of Code - Day 5")

	data, err := os.ReadFile("inputs/day5.txt")
	if err != nil {
		panic(err)
	}

	input := string(data)
	fmt.Println("Part 1:", sumReachable(input, 3, 0))
	fmt.Println("Part 2:", sumReachable(input, 0, 4))
}

func sumReachable(input string, pressLimit, digitLimit int) string {
	buttons := strings.Fields(input)
	for i, label := range buttons {
		if len(label) < 3 || label[0] != '[' || label[len(label)-1] != ']' {
			panic("invalid button: " + label)
		}
		buttons[i] = label[1 : len(label)-1]
	}

	seen := map[string]bool{"0": true}
	frontier := []string{"0"}
	var total big.Int

	for presses := 0; len(frontier) > 0 && (pressLimit == 0 || presses < pressLimit); presses++ {
		var next []string
		for _, display := range frontier {
			for _, button := range buttons {
				result := press(display, button)
				if seen[result] || (digitLimit > 0 && len(result) > digitLimit) {
					continue
				}

				seen[result] = true
				next = append(next, result)
				total.Add(&total, decimal(result))
			}
		}
		frontier = next
	}

	return total.String()
}

func press(display, button string) string {
	switch {
	case button == "bksp":
		if len(display) == 1 {
			return "0"
		}
		return display[:len(display)-1]
	case button == "oct":
		return decimal(display).Text(8)
	case strings.HasPrefix(button, "*"):
		value := decimal(display)
		return value.Mul(value, decimal(button[1:])).String()
	case strings.HasPrefix(button, "/"):
		divisor := decimal(button[1:])
		if divisor.Sign() == 0 {
			panic("division by zero: " + button)
		}
		value := decimal(display)
		return value.Quo(value, divisor).String()
	}

	if from, to, ok := strings.Cut(button, "->"); ok {
		decimal(from)
		decimal(to)
		return decimal(strings.ReplaceAll(display, from, to)).String()
	}

	number := decimal(button)
	if display == "0" {
		return number.String()
	}
	return display + button
}

func decimal(digits string) *big.Int {
	value, ok := new(big.Int).SetString(digits, 10)
	if !ok || digits[0] == '+' || digits[0] == '-' {
		panic("invalid decimal: " + digits)
	}
	return value
}
