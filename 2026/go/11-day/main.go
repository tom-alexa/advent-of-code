package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const ITEM_NUMBER = 2026

type Interval struct {
	lo, hi int64
}

type Intervals struct {
	data []Interval
}

func (interval *Intervals) Len() int { return len(interval.data) }
func (interval *Intervals) Less(i, j int) bool {
	if interval.data[i].lo != interval.data[j].lo {
		return interval.data[i].lo < interval.data[j].lo
	}
	return interval.data[i].hi < interval.data[j].hi
}
func (interval *Intervals) Swap(i, j int) {
	tmp := interval.data[i]
	interval.data[i] = interval.data[j]
	interval.data[j] = tmp
}

type Set[T comparable] map[T]bool

const (
	ADD = iota
	SUBTRACT
	LESS
	GREATER
)

type IfInstruction struct {
	IfValue int64
	IfType  int
}

type Instruction struct {
	IValue         int64
	IType          int
	IIfInstruction *IfInstruction
}

func main() {
	start := time.Now()

	software := parse()

	solution1 := part1(software)
	solution2 := part2(software)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)

	fmt.Printf("\nTime: %.3f ms\n", float64(elapsed.Microseconds())/float64(1000))
}

func parse() (software []Instruction) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		parts := strings.Fields(line)
		if parts[0] != "acc" || parts[1] != "=" {
			panic("invalid input")
		}
		var value int64
		var itype int
		if parts[2] == "acc" {
			if parts[3] != "+" {
				panic("invalid input")
			}
			v, err := strconv.Atoi(parts[4])
			if err != nil {
				panic(err)
			}
			value = int64(v)
			itype = ADD
		} else {
			if parts[3] != "-" || parts[4] != "acc" {
				panic("invalid input")
			}
			v, err := strconv.Atoi(parts[2])
			if err != nil {
				panic(err)
			}
			value = int64(v)
			itype = SUBTRACT
		}
		instruction := Instruction{IValue: value, IType: itype}
		if len(parts) > 5 {
			var ifValue int64
			var ifType int
			if parts[5] != "if" || parts[6] != "acc" {
				panic("invalid input")
			}
			switch parts[7] {
			case "<":
				v, err := strconv.Atoi(parts[8])
				if err != nil {
					panic(err)
				}
				ifValue = int64(v)
				ifType = LESS
			case ">":
				v, err := strconv.Atoi(parts[8])
				if err != nil {
					panic(err)
				}
				ifValue = int64(v)
				ifType = GREATER
			default:
				panic("invalid input")
			}
			instruction.IIfInstruction = &IfInstruction{IfValue: ifValue, IfType: ifType}
		}
		software = append(software, instruction)
	}
	return software
}

func part1(software []Instruction) int64 {
	return runSoftware1(2026, software)
}

func part2(software []Instruction) int {
	return runSoftware2(2026, software)
}

func runSoftware1(initialValue int64, software []Instruction) int64 {
	acc := initialValue
	for _, instruction := range software {
		acc = runInstruction(acc, instruction)
	}
	return acc
}

func runSoftware2(initialValue int64, software []Instruction) int {
	acc := initialValue
	idx := make(Set[int64])
	return runReverseInstruction(acc, len(software)-1, software, idx, make(map[[2]int64]int))
}

func runInstruction(acc int64, instruction Instruction) int64 {
	switch instruction.IType {
	case ADD:
		if isConditionTrue(acc, instruction.IIfInstruction) {
			return acc + instruction.IValue
		}
	case SUBTRACT:
		if isConditionTrue(acc, instruction.IIfInstruction) {
			return instruction.IValue - acc
		}
	}
	return acc
}

func updateInterval(instruction Instruction, interval Interval) (a int64, b int64) {
	switch instruction.IType {
	case ADD:
		a = interval.lo - instruction.IValue
		b = interval.hi - instruction.IValue
	case SUBTRACT:
		b = instruction.IValue - interval.lo
		a = instruction.IValue - interval.hi
	}
	return a, b
}

func calculateIntervals(intervals Intervals) (total int) {
	for _, interval := range intervals.data {
		total += int(interval.hi) - int(interval.lo) + 1
	}
	return total
}

func mergeIntervals(intervals Intervals) Intervals {
	sort.Sort(&intervals)
	var newIntervals []Interval
	for _, interval := range intervals.data {
		if interval.lo > interval.hi {
			continue
		}
		if len(newIntervals) > 0 && interval.lo <= newIntervals[len(newIntervals)-1].hi+1 {
			newIntervals[len(newIntervals)-1] = Interval{lo: newIntervals[len(newIntervals)-1].lo, hi: interval.hi}
		} else {
			newIntervals = append(newIntervals, interval)
		}
	}
	intervals.data = newIntervals
	return intervals
}

func runReverseInstruction(
	acc int64, instructionIndex int, software []Instruction, idx Set[int64], saved map[[2]int64]int,
) (total int) {

	startInterval := Interval{lo: ITEM_NUMBER, hi: ITEM_NUMBER}
	intervals := Intervals{}
	intervals.data = append(intervals.data, startInterval)

	for i := instructionIndex; i >= 0; i-- {
		nInt := Intervals{}
		var newIntervals []Interval
		instruction := software[i]
		for _, interval := range intervals.data {
			a, b := updateInterval(instruction, interval)
			if instruction.IIfInstruction == nil {
				newIntervals = append(newIntervals, Interval{lo: a, hi: b})
				continue
			}
			y := instruction.IIfInstruction.IfValue
			switch instruction.IIfInstruction.IfType {
			case LESS:
				newIntervals = append(newIntervals, Interval{lo: a, hi: min(b, y-1)})
				newIntervals = append(newIntervals, Interval{lo: max(interval.lo, y), hi: interval.hi})
			case GREATER:
				newIntervals = append(newIntervals, Interval{lo: max(a, y+1), hi: b})
				newIntervals = append(newIntervals, Interval{lo: interval.lo, hi: min(interval.hi, y)})
			}
		}
		nInt.data = newIntervals
		nInt = mergeIntervals(nInt)
		intervals.data = nInt.data
	}
	return calculateIntervals(intervals)

	// item := [2]int64{acc, int64(instructionIndex)}
	// v, ok := saved[item]
	// if ok {
	// 	return v
	// }
	if instructionIndex < 0 {
		return 1
	}
	instruction := software[instructionIndex]
	switch instruction.IType {
	case ADD:
		newAcc := acc - instruction.IValue
		if !isConditionTrue(acc, instruction.IIfInstruction) {
			total += runReverseInstruction(acc, instructionIndex-1, software, idx, saved)
		}
		if isConditionTrue(newAcc, instruction.IIfInstruction) {
			total += runReverseInstruction(newAcc, instructionIndex-1, software, idx, saved)
		}
	case SUBTRACT:
		newAcc := instruction.IValue - acc
		if !isConditionTrue(acc, instruction.IIfInstruction) {
			total += runReverseInstruction(acc, instructionIndex-1, software, idx, saved)
		}
		if isConditionTrue(newAcc, instruction.IIfInstruction) {
			total += runReverseInstruction(newAcc, instructionIndex-1, software, idx, saved)
		}
	}
	if instructionIndex > 70 {
		fmt.Println(instructionIndex)
	}
	// saved[item] = total
	return total
}

func isConditionTrue(acc int64, ifInstruction *IfInstruction) bool {
	if ifInstruction == nil {
		return true
	}
	switch ifInstruction.IfType {
	case LESS:
		return acc < ifInstruction.IfValue
	case GREATER:
		return acc > ifInstruction.IfValue
	default:
		return false
	}
}
