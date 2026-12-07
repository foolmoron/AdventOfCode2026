package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	main1()
	main2()
}

type Grid struct {
	cells [][]bool
}

func NewGrid(input string) Grid {
	split := strings.Split(input, "\n")
	cells := make([][]bool, len(split))
	for y := range cells {
		cells[y] = make([]bool, len(strings.Trim(split[y], "\r\n")))
	}
	for y, line := range strings.Split(input, "\n") {
		for x, cell := range strings.Trim(line, "\r\n") {
			cells[x][y] = cell == '#'
		}
	}
	return Grid{
		cells,
	}
}

func main1() {
	grid := NewGrid(input)
	count := 0
	for y := range grid.cells {
		for x := range grid.cells[y] {
			sideMax := min(len(grid.cells)-y, len(grid.cells[0])-x)
			for side := 1; side < sideMax; side++ {
				matches := true
				matches = matches && grid.cells[x][y]
				matches = matches && grid.cells[x+side][y]
				matches = matches && grid.cells[x][y+side]
				matches = matches && grid.cells[x+side][y+side]
				if matches {
					count++
				}
			}
		}
	}
	fmt.Println(count)
}

func main2() {
	grid := NewGrid(input)
	count := 0
	for y := range grid.cells {
		for x := range grid.cells[y] {
			sideMax := min(len(grid.cells)-y, len(grid.cells[0])-x)
			for side := 1; side < sideMax; side++ {
				for rot := 0; rot < side; rot++ {
					matches := true
					matches = matches && grid.cells[x+rot][y]
					matches = matches && grid.cells[x+side][y+rot]
					matches = matches && grid.cells[x][y+side-rot]
					matches = matches && grid.cells[x+side-rot][y+side]
					if matches {
						count++
					}
				}
			}
		}
	}
	fmt.Println(count)
}
