package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	main1()
	main2()
}

var WAYPOINTS = "roygbv"

func main1() {
	sum := 0
	curr := 0
	for _, r := range input {
		val := strings.IndexByte(WAYPOINTS, byte(r))
		if curr >= val {
			val += len(WAYPOINTS)
		}
		sum += val - curr
		curr = val % len(WAYPOINTS)
	}
	fmt.Println(sum)
}

var SORT_KEY = "rvbgyo"

func main2() {
	runes := []rune(input)
	slices.SortFunc(runes, func(a, b rune) int {
		return cmp.Compare(strings.IndexByte(SORT_KEY, byte(a)), strings.IndexByte(SORT_KEY, byte(b)))
	})

	sum := 0
	curr := 0
	for _, r := range runes {
		val := strings.IndexByte(WAYPOINTS, byte(r))
		if curr >= val {
			val += len(WAYPOINTS)
		}
		sum += val - curr
		curr = val % len(WAYPOINTS)
	}
	fmt.Println(sum)
}
