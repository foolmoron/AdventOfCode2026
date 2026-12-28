package main

import (
	_ "embed"
	"fmt"
	"iter"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	main1()
	main2()
}

func main1() {
	seq := strings.Lines(input)
	next, stop := iter.Pull(seq)
	defer stop()
	s, _ := next()
	seed := strings.Split(strings.Trim(s, "\r\n"), ": ")[1]
	s, _ = next()
	start, _ := strconv.Atoi(strings.Split(strings.Trim(s, "\r\n"), ": ")[1])
	s, _ = next()
	length, _ := strconv.Atoi(strings.Split(strings.Trim(s, "\r\n"), ": ")[1])

	str := []byte(seed)
	i := 0
	for len(str) < (start + length) {
		for c := i + i; c >= i; c-- {
			str = append(str, str[c])
		}
		i++
	}

	fmt.Println(string(str[start-1 : start+length-1]))
}

func main2() {
	fmt.Println(input)
}
