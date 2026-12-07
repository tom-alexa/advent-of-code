package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"gonum.org/v1/gonum/mat"
)

const (
	LOCATION_PART_1 = "SHOVEL"
	LOCATION_PART_2 = "X"
)

type Line struct {
	name      string
	ltype     string // at, diff, between
	intValues [2]int
	strValues [2]string
}

func main() {
	start := time.Now()

	lines := parse()

	idx := getLocationIDs(lines)
	X, _ := solve(idx, lines)

	solution1 := part1(idx, X)
	solution2 := part2(idx, X)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d,%d\n", solution1[0], solution1[1])
	fmt.Printf("Part 2: %d,%d\n", solution2[0], solution2[1])

	fmt.Printf("\nTime: %d ms\n", elapsed.Milliseconds())
}

// ----- parse -----

func parse() (lines []Line) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		parts := strings.Fields(line)
		switch parts[2] {
		case "at":
			lines = parseAt(parts, lines)
		case "between":
			lines = parseBetween(parts, lines)
		default:
			lines = parseDiff(parts, lines)
		}
	}
	return lines
}

func parseAt(parts []string, lines []Line) []Line {
	name := parts[0]
	values := strings.Split(parts[3], ",")
	n1, _ := strconv.Atoi(values[0])
	n2, _ := strconv.Atoi(values[1])
	lines = append(lines, Line{name: name, ltype: "at", intValues: [2]int{n1, n2}})
	return lines
}
func parseBetween(parts []string, lines []Line) []Line {
	name := parts[0]
	other1 := parts[3]
	other2 := parts[5]
	lines = append(lines, Line{name: name, ltype: "between", strValues: [2]string{other1, other2}})
	return lines
}

func parseDiff(parts []string, lines []Line) []Line {
	name := parts[0]
	other := parts[4]
	values := strings.Split(parts[2], ",")
	n1, _ := strconv.Atoi(values[0])
	n2, _ := strconv.Atoi(values[1])
	lines = append(lines, Line{name: name, ltype: "diff", intValues: [2]int{n1, n2}, strValues: [2]string{other, ""}})
	return lines
}

// ----- solutions -----

func part1(idx map[string]int, X *mat.Dense) [2]int {
	x := int(math.Round(X.At(idx[LOCATION_PART_1], 0)))
	y := int(math.Round(X.At(idx[LOCATION_PART_1], 1)))
	return [2]int{x, y}
}
func part2(idx map[string]int, X *mat.Dense) [2]int {
	x := int(math.Round(X.At(idx[LOCATION_PART_2], 0)))
	y := int(math.Round(X.At(idx[LOCATION_PART_2], 1)))
	return [2]int{x, y}
}

// ----- computations -----

func solve(idx map[string]int, lines []Line) (*mat.Dense, error) {
	A, B := createMatrices(idx, lines)
	var X mat.Dense
	if err := X.Solve(A, B); err != nil {
		return &X, err
	}
	return &X, nil
}

func getLocationIDs(lines []Line) map[string]int {
	locations := make(map[string]int)
	for _, line := range lines {
		for _, name := range [3]string{line.name, line.strValues[0], line.strValues[1]} {
			if name == "" {
				continue
			}
			_, ok := locations[name]
			if !ok {
				locations[name] = len(locations)
			}
		}
	}
	return locations
}

func createMatrices(idx map[string]int, lines []Line) (*mat.Dense, *mat.Dense) {
	rows, cols := len(lines), len(idx)
	A := mat.NewDense(rows, cols, nil)
	B := mat.NewDense(rows, 2, nil)
	for r, line := range lines {
		switch line.ltype {
		case "at":
			A.Set(r, idx[line.name], 1)
			B.Set(r, 0, float64(line.intValues[0]))
			B.Set(r, 1, float64(line.intValues[1]))
		case "diff":
			A.Set(r, idx[line.name], 1)
			A.Set(r, idx[line.strValues[0]], -1)
			B.Set(r, 0, float64(line.intValues[0]))
			B.Set(r, 1, float64(line.intValues[1]))
		case "between":
			A.Set(r, idx[line.name], 2)
			A.Set(r, idx[line.strValues[0]], -1)
			A.Set(r, idx[line.strValues[1]], -1)
		}
	}
	return A, B
}
