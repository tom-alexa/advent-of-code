package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Set[T comparable] map[T]bool

func main() {
	start := time.Now()

	lightIDs := parse()

	solution1 := part1(lightIDs)
	solution2 := part2(lightIDs)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d,%d\n", solution2[0], solution2[1])

	fmt.Printf("\nTime: %d ms\n", elapsed.Milliseconds())
}

func parse() map[int]Set[int] {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	lightIDs := make(map[int]Set[int])
	for line := range strings.SplitSeq(in, "\n") {
		parts := strings.Split(line, "-")
		n, _ := strconv.Atoi(parts[0])
		_, ok := lightIDs[n]
		if !ok {
			lightIDs[n] = make(Set[int])
		}
		for mStr := range strings.SplitSeq(parts[1], ",") {
			m, _ := strconv.Atoi(mStr)
			_, ok := lightIDs[m]
			if !ok {
				lightIDs[m] = make(Set[int])
			}
			lightIDs[n][m] = true
			lightIDs[m][n] = true
		}
	}
	return lightIDs
}

func part1(lightIDs map[int]Set[int]) int {
	farthestFromEdge := 0
	farthestDistance := 0
	for n := range lightIDs {
		distance := getDistanceFromEdge(n, lightIDs)
		if distance > farthestDistance {
			farthestDistance = distance
			farthestFromEdge = n
		}
	}
	return farthestFromEdge
}

func part2(lightIDs map[int]Set[int]) [2]int {
	return [2]int{-1, -1}
}

func getDistanceFromEdge(n int, lightIDs map[int]Set[int]) int {
	var q [][2]int
	q = append(q, [2]int{n, 0})
	visited := make(Set[int])
	visited[n] = true
	for len(q) > 0 {
		item := q[0]
		q = q[1:]
		m := item[0]
		d := item[1]
		if len(lightIDs[m]) < 4 {
			return d
		}
		for nextM := range lightIDs[m] {
			_, ok := visited[nextM]
			if ok {
				continue
			}
			q = append(q, [2]int{nextM, d + 1})
			visited[nextM] = true
		}
	}
	return -1
}
