package main

import (
	_ "embed"
	"fmt"
	"iter"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	// main1()
	main2()
}

const CHARS = "roygbv"

func IterCandidates() iter.Seq[string] {
	return func(yield func(string) bool) {
		n := 1
		for {
			max := len(CHARS)
			nums := make([]int, n)
			str := make([]byte, n)

			for {
				for s := range str {
					str[s] = CHARS[nums[s]]
				}
				if !yield(string(str)) {
					return
				}

				done := false
				for inc := 0; inc < n; inc++ {
					nums[inc]++
					if nums[inc] >= max {
						if inc < n-1 {
							nums[inc] = 0
							continue
						} else {
							done = true
							break
						}
					} else {
						break
					}
				}
				if done {
					break
				}
			}
			n++
		}
	}
}

func FindCandidateLen1(line string) int {
	for candidate := range IterCandidates() {
		c := 0
		match := true
		for _, char := range line {
			match = match && char == '?' || byte(char) == candidate[c]
			if !match {
				break
			}
			c = (c + 1) % len(candidate)
		}
		if match {
			return len(candidate)
		}
	}
	return 0
}

func main1() {
	sum := 0
	for line := range strings.Lines(input) {
		sum += FindCandidateLen1(strings.Trim(line, "\r\n"))
	}
	fmt.Println(sum)
}

func isValidWithSteps(step int, line string, options *[]map[rune]struct{}) bool {
	for l, lineChar := range line {
		if lineChar == '?' {
			continue
		}
		phase := l % step
		for i := phase; i < len(line); i += step {
			for _, c := range CHARS {
				if c == lineChar {
					continue
				}
				m := (*options)[i]
				delete(m, c)
				if len(m) == 0 {
					return false
				}
			}
		}
	}
	return true
}

func main2() {
	line := strings.ReplaceAll(input, "\r", "")
	line = strings.ReplaceAll(input, "\n", "")

	min := -1
	for step := 1; step < len(line); step++ {
		options := make([]map[rune]struct{}, len(line))
		for l := range line {
			options[l] = make(map[rune]struct{})
			for _, c := range CHARS {
				options[l][c] = struct{}{}
			}
		}
		if isValidWithSteps(step, line, &options) {
			min = step
			break
		}
	}

	fmt.Println(min)
}
