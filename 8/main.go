package main

import (
	_ "embed"
	"fmt"
	"iter"
	"slices"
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
		// fmt.Println(i, "\t", string(str))
	}

	fmt.Println(string(str[start-1 : start+length-1]))
}

func main2() {
	seq := strings.Lines(input)
	next, stop := iter.Pull(seq)
	defer stop()
	s, _ := next()
	seed := strings.Split(strings.Trim(s, "\r\n"), ": ")[1]
	s, _ = next()
	start, _ := strconv.Atoi(strings.Split(strings.Trim(s, "\r\n"), ": ")[1])
	start += 100000000000000
	s, _ = next()
	length, _ := strconv.Atoi(strings.Split(strings.Trim(s, "\r\n"), ": ")[1])

	countVirtual := len(seed)
	iVirtual := 0
	for countVirtual < (start + length) {
		iVirtual++
		countVirtual += iVirtual
	}

	str := []byte(seed)
	i := 0
	for len(str) < 2*iVirtual {
		for c := i + i; c >= i; c-- {
			str = append(str, str[c])
		}
		i++
	}
	// fmt.Println(i, string(str))
	curr := slices.Clone(str[iVirtual-1 : 2*iVirtual-1])
	slices.Reverse(curr)
	prev := slices.Clone(str[(iVirtual-1)-1 : 2*(iVirtual-1)-1])
	slices.Reverse(prev)
	lastChunk := string(prev) + string(curr)
	lastChunkIdx := countVirtual - (iVirtual) - (iVirtual - 1)

	a := start - lastChunkIdx - 1
	slice := lastChunk[a : a+length]
	fmt.Println(string(slice))
}
