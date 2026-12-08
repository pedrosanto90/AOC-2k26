package day7

import (
	"fmt"
	"math/big"
	"os"
	"strings"
)

type point struct {
	x, y *big.Rat
}

func (p point) String() string {
	return p.x.RatString() + "," + p.y.RatString()
}

func (p point) add(other point) point {
	return point{new(big.Rat).Add(p.x, other.x), new(big.Rat).Add(p.y, other.y)}
}

func (p point) scale(factor *big.Rat) point {
	return point{new(big.Rat).Mul(p.x, factor), new(big.Rat).Mul(p.y, factor)}
}

type equation struct {
	terms map[string]*big.Rat
	value point
}

func (row equation) addTerm(name string, coefficient *big.Rat) {
	if previous, ok := row.terms[name]; ok {
		coefficient = new(big.Rat).Add(previous, coefficient)
	}
	if coefficient.Sign() == 0 {
		delete(row.terms, name)
	} else {
		row.terms[name] = coefficient
	}
}

func Run() {
	fmt.Println("Advent of Code - Day 7")

	data, err := os.ReadFile("inputs/day7.txt")
	if err != nil {
		panic(err)
	}

	input := string(data)
	fmt.Println("Part 1:", locate(input, "SHOVEL"))
	fmt.Println("Part 2:", locate(input, "X"))
}

func locate(input, target string) point {
	pivots := make(map[string]equation)
	for _, row := range relatedEquations(readEquations(input), target) {
		for len(row.terms) != 0 {
			// Leave the target for last so its pivot row contains only that unknown.
			pivot := target
			for name := range row.terms {
				if name != target && (pivot == target || name < pivot) {
					pivot = name
				}
			}

			previous, ok := pivots[pivot]
			if !ok {
				pivots[pivot] = row
				break
			}

			factor := new(big.Rat).Quo(row.terms[pivot], previous.terms[pivot])
			factor.Neg(factor)
			for name, coefficient := range previous.terms {
				row.addTerm(name, new(big.Rat).Mul(coefficient, factor))
			}
			row.value = row.value.add(previous.value.scale(factor))
		}
		if len(row.terms) == 0 && (row.value.x.Sign() != 0 || row.value.y.Sign() != 0) {
			panic("inconsistent instructions for " + target)
		}
	}

	row, ok := pivots[target]
	if !ok {
		panic("cannot determine coordinates for " + target)
	}
	return row.value.scale(new(big.Rat).Inv(row.terms[target]))
}

func readEquations(input string) []equation {
	var rows []equation
	for line := range strings.SplitSeq(input, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) < 4 || fields[1] != "is" {
			panic("invalid location: " + line)
		}
		name := fields[0]
		rule := fields[2:]
		row := equation{
			terms: map[string]*big.Rat{name: big.NewRat(1, 1)},
			value: point{new(big.Rat), new(big.Rat)},
		}
		switch {
		case len(rule) == 2 && rule[0] == "at":
			row.value = parsePoint(rule[1])
		case len(rule) == 3 && rule[1] == "from":
			row.addTerm(rule[2], big.NewRat(-1, 1))
			row.value = parsePoint(rule[0])
		case len(rule) == 4 && rule[0] == "between" && rule[2] == "and":
			row.addTerm(name, big.NewRat(1, 1))
			row.addTerm(rule[1], big.NewRat(-1, 1))
			row.addTerm(rule[3], big.NewRat(-1, 1))
		default:
			panic("invalid instruction for " + name)
		}
		rows = append(rows, row)
	}
	return rows
}

func relatedEquations(rows []equation, target string) []equation {
	byName := make(map[string][]int)
	for i, row := range rows {
		for name := range row.terms {
			byName[name] = append(byName[name], i)
		}
	}

	pending := []string{target}
	seen := map[string]bool{target: true}
	related := make([]bool, len(rows))
	for i := 0; i < len(pending); i++ {
		for _, index := range byName[pending[i]] {
			if related[index] {
				continue
			}
			related[index] = true
			for name := range rows[index].terms {
				if !seen[name] {
					seen[name] = true
					pending = append(pending, name)
				}
			}
		}
	}

	var result []equation
	for i, row := range rows {
		if related[i] {
			result = append(result, row)
		}
	}
	return result
}

func parsePoint(text string) point {
	x, y, ok := strings.Cut(text, ",")
	if !ok {
		panic("invalid coordinates: " + text)
	}
	px, validX := new(big.Rat).SetString(x)
	py, validY := new(big.Rat).SetString(y)
	if !validX || !validY {
		panic("invalid coordinates: " + text)
	}
	return point{px, py}
}
