package day6

import (
	"fmt"
	"image"
	"os"
	"slices"
	"strconv"
	"strings"
)

func Run() {
	fmt.Println("Advent of Code - Day 6")

	data, err := os.ReadFile("inputs/day6.txt")
	if err != nil {
		panic(err)
	}

	connections := readConnections(string(data))
	fmt.Println("Part 1:", middleLight(connections))

	anchors := [3]image.Point{image.Pt(47, 30), image.Pt(29, 59), image.Pt(56, 35)}
	location := locateLight(connections, anchors, 2026)
	fmt.Printf("Part 2: %d,%d\n", location.X, location.Y)
}

func readConnections(input string) map[int][]int {
	connections := make(map[int][]int)
	for _, line := range strings.Fields(input) {
		id, neighbors, ok := strings.Cut(line, "-")
		if !ok {
			panic("invalid connection: " + line)
		}
		from, err := strconv.Atoi(id)
		if err != nil {
			panic(err)
		}

		for _, neighbor := range strings.Split(neighbors, ",") {
			to, err := strconv.Atoi(neighbor)
			if err != nil {
				panic(err)
			}
			if !slices.Contains(connections[from], to) {
				connections[from] = append(connections[from], to)
				connections[to] = append(connections[to], from)
			}
		}
	}
	return connections
}

func middleLight(connections map[int][]int) int {
	var boundary []int
	for light, neighbors := range connections {
		if len(neighbors) < 4 {
			boundary = append(boundary, light)
		}
	}

	distances := wireDistances(connections, boundary)
	farthest := -1
	var middle, count int
	for light, distance := range distances {
		if distance > farthest {
			farthest, middle, count = distance, light, 0
		}
		if distance == farthest {
			count++
		}
	}

	if count != 1 || len(distances) != len(connections) {
		panic("expected a unique middle light in a connected grid")
	}
	return middle
}

func locateLight(connections map[int][]int, anchors [3]image.Point, target int) image.Point {
	var corners []int
	for light, neighbors := range connections {
		if len(neighbors) == 2 {
			corners = append(corners, light)
		}
	}
	if len(corners) != 4 {
		panic("expected four corners in the grid")
	}

	fromOrigin := wireDistances(connections, corners[:1])
	if len(fromOrigin) != len(connections) {
		panic("expected a connected grid")
	}
	for _, light := range []int{1, 2, 3, target} {
		if _, ok := fromOrigin[light]; !ok {
			panic(fmt.Sprintf("light %d is missing from the grid", light))
		}
	}

	adjacent := corners[1]
	for _, corner := range corners[2:] {
		if fromOrigin[corner] < fromOrigin[adjacent] {
			adjacent = corner
		}
	}
	fromAdjacent := wireDistances(connections, []int{adjacent})
	span := fromOrigin[adjacent]
	position := func(light int) image.Point {
		// Moving along this axis adds to one corner distance and subtracts from the other.
		x := (fromOrigin[light] - fromAdjacent[light] + span) / 2
		return image.Pt(x, fromOrigin[light]-x)
	}

	first := position(1)
	second := position(2).Sub(first)
	third := position(3).Sub(first)
	wantSecond := anchors[1].Sub(anchors[0])
	wantThird := anchors[2].Sub(anchors[0])
	for _, swapAxes := range []bool{false, true} {
		for _, signX := range []int{1, -1} {
			for _, signY := range []int{1, -1} {
				orient := func(point image.Point) image.Point {
					if swapAxes {
						point.X, point.Y = point.Y, point.X
					}
					return image.Pt(signX*point.X, signY*point.Y)
				}
				if orient(second) == wantSecond && orient(third) == wantThird {
					return anchors[0].Add(orient(position(target).Sub(first)))
				}
			}
		}
	}
	panic("anchor coordinates do not match the grid")
}

func wireDistances(connections map[int][]int, starts []int) map[int]int {
	distances := make(map[int]int, len(connections))
	queue := slices.Clone(starts)
	for _, light := range queue {
		distances[light] = 0
	}
	for i := 0; i < len(queue); i++ {
		light := queue[i]
		for _, neighbor := range connections[light] {
			if _, seen := distances[neighbor]; !seen {
				distances[neighbor] = distances[light] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	return distances
}
