package day1

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Occur struct {
	Id   int
	Freq int
}

func Run() {
	fileName := "inputs/day1.txt"
	fmt.Println("Advent of Code - Day 1")
	ids := readFile(fileName)
	mostFreq := mostFrequent(ids)

	fmt.Println(mostFreq[0].Id * mostFreq[1].Id * mostFreq[2].Id)
}

func readFile(fileName string) []int {
	var ids []int

	file, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil {
			panic(err)
		}

		ids = append(ids, id)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return ids
}

func mostFrequent(ids []int) []Occur {
	var mostFreqIds []Occur
	freqs := make(map[int]int)

	for _, id := range ids {
		freqs[id]++
	}

	for id, freq := range freqs {
		mostFreqIds = append(mostFreqIds, Occur{
			Id:   id,
			Freq: freq,
		})
	}

	sort.Slice(mostFreqIds, func(i, j int) bool {
		return mostFreqIds[i].Freq < mostFreqIds[j].Freq
	})

	return mostFreqIds
}
