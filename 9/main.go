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
	// main2()
}

const UP = 1 << 0
const RIGHT = 1 << 1
const DOWN = 1 << 2
const LEFT = 1 << 3

type Cell struct {
	c             byte
	availableDirs byte
}

var dirs = map[byte]byte{
	UP | DOWN:    '|',
	LEFT | RIGHT: '-',
	UP | LEFT:    'J',
	UP | RIGHT:   'L',
	DOWN | LEFT:  '7',
	DOWN | RIGHT: 'F',
}

var vals = map[byte]int{
	'.': 0,
	'#': 0,
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func print(grid [][]Cell) {
	for _, r := range grid {
		for _, c := range r {
			fmt.Print(string(c.c))
		}
		fmt.Println()
	}
	fmt.Println("~~~")
	for _, r := range grid {
		for _, c := range r {
			fmt.Printf("%X", c.availableDirs)
		}
		fmt.Println()
	}
	fmt.Println("!")
}

func sum(grid [][]Cell) int {
	sum := 0
	for y := range len(grid) {
		for x := range len(grid) {
			sum += vals[grid[y][x].c] * ((y + 1) + 1000*(x))
		}
	}
	return sum
}

func main1() {
	size := len(strings.Split(input, "\n"))
	grid := make([][]Cell, size)
	for i := range grid {
		grid[i] = make([]Cell, size)
	}
	y := 0
	for line := range strings.Lines(input) {
		x := 0
		for _, r := range strings.Trim(line, "\r\n") {
			grid[y][x] = Cell{
				c:             byte(r),
				availableDirs: UP | DOWN | LEFT | RIGHT,
			}
			x++
		}
		y++
	}

	process := func() bool {
		touched := false
		for y := range len(grid) {
			for x := range len(grid) {
				if grid[y][x].c != '.' {
					continue
				}

				// elimination
				if y-1 < 0 || (grid[y-1][x].c != '.' && grid[y-1][x].c != 'F' && grid[y-1][x].c != '7' && grid[y-1][x].c != '|') {
					grid[y][x].availableDirs = grid[y][x].availableDirs &^ UP
				}
				if y+1 >= len(grid) || (grid[y+1][x].c != '.' && grid[y+1][x].c != 'J' && grid[y+1][x].c != 'L' && grid[y+1][x].c != '|') {
					grid[y][x].availableDirs = grid[y][x].availableDirs &^ DOWN
				}
				if x-1 < 0 || (grid[y][x-1].c != '.' && grid[y][x-1].c != 'F' && grid[y][x-1].c != 'L' && grid[y][x-1].c != '-') {
					grid[y][x].availableDirs = grid[y][x].availableDirs &^ LEFT
				}
				if x+1 >= len(grid) || (grid[y][x+1].c != '.' && grid[y][x+1].c != '7' && grid[y][x+1].c != 'J' && grid[y][x+1].c != '-') {
					grid[y][x].availableDirs = grid[y][x].availableDirs &^ RIGHT
				}

				// neighbors
				if y-1 >= 0 && y+1 < len(grid) && (grid[y-1][x].c == 'F' || grid[y-1][x].c == '7' || grid[y-1][x].c == '|') && (grid[y+1][x].c == 'L' || grid[y+1][x].c == 'J' || grid[y+1][x].c == '|') {
					grid[y][x].availableDirs = UP | DOWN
				} else if x-1 >= 0 && x+1 < len(grid) && (grid[y][x-1].c == 'F' || grid[y][x-1].c == 'L' || grid[y][x-1].c == '-') && (grid[y][x+1].c == '7' || grid[y][x+1].c == 'J' || grid[y][x+1].c == '-') {
					grid[y][x].availableDirs = LEFT | RIGHT
				} else if y-1 >= 0 && x-1 >= 0 && (grid[y-1][x].c == 'F' || grid[y-1][x].c == '7' || grid[y-1][x].c == '|') && (grid[y][x-1].c == 'F' || grid[y][x-1].c == 'L' || grid[y][x-1].c == '-') {
					grid[y][x].availableDirs = UP | LEFT
				} else if y-1 >= 0 && x+1 < len(grid) && (grid[y-1][x].c == 'F' || grid[y-1][x].c == '7' || grid[y-1][x].c == '|') && (grid[y][x+1].c == '7' || grid[y][x+1].c == 'J' || grid[y][x+1].c == '-') {
					grid[y][x].availableDirs = UP | RIGHT
				} else if y+1 < len(grid) && x-1 >= 0 && (grid[y+1][x].c == 'L' || grid[y+1][x].c == 'J' || grid[y+1][x].c == '|') && (grid[y][x-1].c == 'F' || grid[y][x-1].c == 'L' || grid[y][x-1].c == '-') {
					grid[y][x].availableDirs = DOWN | LEFT
				} else if y+1 < len(grid) && x+1 < len(grid) && (grid[y+1][x].c == 'L' || grid[y+1][x].c == 'J' || grid[y+1][x].c == '|') && (grid[y][x+1].c == '7' || grid[y][x+1].c == 'J' || grid[y][x+1].c == '-') {
					grid[y][x].availableDirs = DOWN | RIGHT
				}

				val, ok := dirs[grid[y][x].availableDirs]
				if ok {
					grid[y][x].c = val
					touched = true
				}
			}
		}
		return touched
	}

	for {
		if !process() {
			break
		}
	}

	// print(grid)
	fmt.Println(sum(grid))
}

func main2() {
	fmt.Println(input)
}
