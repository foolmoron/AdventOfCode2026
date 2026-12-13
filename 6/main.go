package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	main1()
	// main2()
}

func main1() {
	grid := make(map[int][]int)
	for line := range strings.Lines(input) {
		split := strings.Split(line, "-")
		id1, _ := strconv.Atoi(split[0])
		if grid[id1] == nil {
			grid[id1] = make([]int, 0)
		}
		for _, item := range strings.Split(strings.TrimSpace(split[1]), ",") {
			id2, _ := strconv.Atoi(item)
			if !slices.Contains(grid[id1], id2) {
				grid[id1] = append(grid[id1], id2)
			}
			if grid[id2] == nil {
				grid[id2] = make([]int, 0)
			}
			if !slices.Contains(grid[id2], id1) {
				grid[id2] = append(grid[id2], id1)
			}
		}
	}

	for len(grid) > 1 {
		toRemove := make([]int, 0)
		for id1, ids := range grid {
			if len(ids) < 4 {
				toRemove = append(toRemove, id1)
			}
		}
		for _, id1 := range toRemove {
			ids := grid[id1]
			delete(grid, id1)
			for _, id := range ids {
				idx := slices.Index(grid[id], id1)
				grid[id] = slices.Delete(grid[id], idx, idx+1)
			}
		}
	}

	for id := range grid {
		fmt.Println(id)
	}
}

func main2() {
	fmt.Println(input)
}
