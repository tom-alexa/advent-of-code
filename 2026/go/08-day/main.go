package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

const SEED_CHANGE = 100000000000000

type PasswordConfig struct {
	seed   string
	start  int
	length int
}

type Set[T comparable] map[T]bool

func main() {
	start := time.Now()

	passwordConfig := parse()

	solution1 := part1(passwordConfig)
	solution2 := part2(passwordConfig)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %s\n", solution1)
	fmt.Printf("Part 2: %s\n", solution2)

	fmt.Printf("\nTime: %.3f ms\n", float64(elapsed.Microseconds())/float64(1000))
}

func parse() PasswordConfig {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	lines := strings.Split(in, "\n")
	parts1 := strings.Split(lines[0], ": ")
	seed := parts1[1]
	parts2 := strings.Split(lines[1], ": ")
	startStr := parts2[1]
	start, _ := strconv.Atoi(startStr)
	parts3 := strings.Split(lines[2], ": ")
	lengthStr := parts3[1]
	length, _ := strconv.Atoi(lengthStr)
	return PasswordConfig{seed: seed, start: start, length: length}
}

func part1(p PasswordConfig) string {
	return solve(p)
}

func part2(p PasswordConfig) string {
	p.start += SEED_CHANGE
	return solve(p)
}

func solve(p PasswordConfig) (password string) {
	for index := p.start; index < p.start+p.length; index++ {
		seedIndex := findSeedIndex(index, len(p.seed))
		password += string(p.seed[seedIndex-1])
	}
	return password
}

func findSeedIndex(p int, length int) int {
	for p > length {
		p -= length
		c := math.Ceil((math.Sqrt(float64(1+8*p)) - 1) / 2)
		p = int(c*(c+1)/2 - float64(p) + c)
	}
	return p
}
