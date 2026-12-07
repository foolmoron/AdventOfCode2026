package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	main1()
	main2()
}

type Range struct {
	s int
	e int
}

func main1() {
	splits := strings.Split(input, ",")
	ranges := make([]Range, 0, len(splits))
	for _, split := range splits {
		se := strings.Split(split, "-")
		s, _ := strconv.Atoi(se[0])
		e, _ := strconv.Atoi(se[1])
		ranges = append(ranges, Range{s, e})
	}

	sum := 0
	for _, r := range ranges {
		for num := r.s; num <= r.e; num++ {
			if isInvalid1(num) {
				sum += num
			}
		}
	}

	fmt.Println(sum)
}

func isInvalid1(n int) bool {
	s := strconv.Itoa(n)

	if len(s)%2 != 0 {
		return false
	}

	i1 := 0
	i2 := len(s) / 2

	for x := 0; x < len(s)/2; x++ {
		if s[i1+x] != s[i2+x] {
			return false
		}
	}

	return true
}

func main2() {
	splits := strings.Split(input, ",")
	ranges := make([]Range, 0, len(splits))
	for _, split := range splits {
		se := strings.Split(split, "-")
		s, _ := strconv.Atoi(se[0])
		e, _ := strconv.Atoi(se[1])
		ranges = append(ranges, Range{s, e})
	}

	sum := 0
	for _, r := range ranges {
		for num := r.s; num <= r.e; num++ {
			if isInvalid2(num) {
				sum += num
			}
		}
	}

	fmt.Println(sum)
}

func isInvalid2(n int) bool {
	s := strconv.Itoa(n)

	for r := 1; r <= len(s)/2; r++ {
		if len(s)%r != 0 {
			continue
		}
		match := true
		for x := 0; x < r; x++ {
			char := s[x]
			for i := x; i < len(s); i += r {
				if s[i] != char {
					match = false
					break
				}
			}
			if !match {
				break
			}
		}
		if match {
			// for i := 0; i < len(s); i += r {
			// 	fmt.Print(s[i:i+r] + "|")
			// }
			// fmt.Println()
			return true
		}
	}

	return false
}
