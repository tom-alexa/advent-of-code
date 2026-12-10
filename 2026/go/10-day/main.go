package main

import (
	"container/heap"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strings"
	"time"
)

type Set[T comparable] map[T]bool

type QueueItem struct {
	state         *big.Int
	nInstructions int
	heuristic     int
}

type PriorityQueue []*QueueItem

func (pq PriorityQueue) Len() int { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].nInstructions+pq[i].heuristic < pq[j].nInstructions+pq[j].heuristic
}
func (pq PriorityQueue) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }

func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(*QueueItem))
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

type Region struct {
	robots   Set[[2]int]
	shelters Set[[2]int]
	crystals [][]bool // true: crystal, false: path
}

func newRegion() *Region {
	region := Region{}
	region.robots = make(Set[[2]int])
	region.shelters = make(Set[[2]int])
	return &region
}

func main() {
	start := time.Now()

	regions := parse()

	solution1 := part1(regions)
	solution2 := part2(regions)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)

	fmt.Printf("\nTime: %.3f ms\n", float64(elapsed.Microseconds())/float64(1000))
}

func parse() (regions []*Region) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for r := range strings.SplitSeq(in, "\n\n") {
		region := newRegion()
		for i, line := range strings.Split(strings.TrimSpace(r), "\n") {
			region.crystals = append(region.crystals, make([]bool, len(line)))
			for j, c := range line {
				switch c {
				case '#':
					region.crystals[i][j] = true
				case '.':
					region.crystals[i][j] = false
				case '@':
					region.robots[[2]int{i, j}] = true
				case 'S':
					region.shelters[[2]int{i, j}] = true
				}
			}
		}
		regions = append(regions, region)
	}
	return regions
}

func part1(regions []*Region) int {
	total := 1
	for _, region := range regions {
		total *= calculateRegionDistances(region)
	}
	return total
}

func part2(regions []*Region) int {
	total := 1
	for _, region := range regions {
		total *= calculateNInstructions(region)
	}
	return total
}

func calculateRegionDistances(region *Region) (total int) {
	for robot := range region.robots {
		total += calculateDistance(robot, region)
	}
	return total
}

func calculateDistance(robot [2]int, region *Region) int {
	type Item struct {
		pos      [2]int
		distance int
	}
	var q []Item
	q = append(q, Item{pos: robot, distance: 0})
	visited := make(Set[[2]int])
	visited[robot] = true
	for len(q) > 0 {
		item := q[0]
		q = q[1:]
		for _, next := range adjacent(item.pos, region) {
			if visited[next] || region.crystals[next[0]][next[1]] {
				continue
			}
			visited[next] = true
			if region.shelters[next] {
				return item.distance + 1
			}
			q = append(q, Item{pos: next, distance: item.distance + 1})
		}
	}
	return -1
}

func calculateNInstructions(region *Region) int {
	pq := &PriorityQueue{}
	heap.Init(pq)
	s := calculateRegionSize(region)
	start := getRobotState(region.robots, s)
	end := getRobotState(region.shelters, s)
	heap.Push(pq, &QueueItem{state: start, nInstructions: 0, heuristic: calculateHeuristic(region.robots, region.shelters, region)})
	visited := make(Set[string])
	for pq.Len() > 0 {
		item := heap.Pop(pq).(*QueueItem)
		if visited[item.state.String()] {
			continue
		}
		visited[item.state.String()] = true
		robots := getRobots(item.state, s)
		for _, diff := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			newRobots := nextNewRobots(robots, diff, region)
			newState := getRobotState(newRobots, s)
			if newState.Cmp(end) == 0 {
				return item.nInstructions + 1
			}
			heap.Push(pq, &QueueItem{state: newState, nInstructions: item.nInstructions + 1, heuristic: calculateHeuristic(newRobots, region.shelters, region)})
		}
	}
	return -1
}

func calculateHeuristic(robots Set[[2]int], shelters Set[[2]int], region *Region) (heuristic int) {
	sss := len(region.crystals[0])
	for r := range robots {
		minimal := 1000000
		rsize := sss / len(robots)
		for s := range shelters {
			rindex := r[1] / rsize
			sindex := s[1] / rsize
			if rindex != sindex {
				continue
			}
			diff1 := max(r[0]-s[0], s[0]-r[0])
			diff2 := max(r[1]-s[1], s[1]-r[1])
			manhatten := diff1 + diff2
			if manhatten < minimal {
				minimal = manhatten
				break
			}
		}
		if heuristic < minimal {
			heuristic = minimal
		}
	}
	return heuristic
}

func nextNewRobots(robots Set[[2]int], diff [2]int, region *Region) Set[[2]int] {
	newRobots := make(Set[[2]int])
	for r := range robots {
		nextPos := [2]int{r[0] + diff[0], r[1] + diff[1]}
		if region.crystals[nextPos[0]][nextPos[1]] {
			newRobots[r] = true
		} else {
			newRobots[nextPos] = true
		}
	}
	return newRobots
}

type Poss struct {
	data [][2]int
}

func (p *Poss) Len() int { return len(p.data) }
func (p *Poss) Less(i, j int) bool {
	if p.data[i][0] != p.data[j][0] {
		return p.data[i][0] < p.data[j][0]
	}
	return p.data[i][1] < p.data[j][1]
}
func (p *Poss) Swap(i, j int) {
	tmp := p.data[i]
	p.data[i] = p.data[j]
	p.data[j] = tmp
}

func getRobotState(robots Set[[2]int], siz int) *big.Int {
	offset := big.NewInt(1)
	rr := Poss{}
	for r := range robots {
		rr.data = append(rr.data, r)
	}
	sort.Sort(&rr)
	state := new(big.Int)
	size := big.NewInt(int64(siz))
	for _, r := range rr.data {
		rx := big.NewInt(int64(r[0]))
		ry := big.NewInt(int64(r[1]))
		rymul := new(big.Int).Mul(ry, size)
		radd := new(big.Int).Add(rx, rymul)
		rmul := new(big.Int).Mul(offset, radd)
		state = new(big.Int).Add(state, rmul)
		offset = new(big.Int).Mul(offset, size)
		offset = new(big.Int).Mul(offset, size)
	}
	return state
}

func getRobots(state *big.Int, siz int) Set[[2]int] {
	robots := make(Set[[2]int])
	size := big.NewInt(int64(siz))
	for state.Cmp(big.NewInt(0)) == 1 {
		x := new(big.Int).Mod(state, size)
		state = new(big.Int).Div(state, size)
		y := new(big.Int).Mod(state, size)
		state = new(big.Int).Div(state, size)
		robot := [2]int{int(x.Int64()), int(y.Int64())}
		robots[robot] = true
	}
	return robots
}

func calculateRegionSize(region *Region) int {
	if len(region.crystals) == 0 {
		return 0
	}
	return len(region.crystals) * len(region.crystals[0])
}

func adjacent(pos [2]int, region *Region) (next [][2]int) {
	for _, diff := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		newPos := [2]int{pos[0] + diff[0], pos[1] + diff[1]}
		if newPos[0] < 0 || newPos[0] >= len(region.crystals) || newPos[1] < 0 || newPos[1] >= len(region.crystals[0]) {
			continue
		}
		next = append(next, newPos)
	}
	return next
}
