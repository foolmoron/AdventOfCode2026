package main

import (
	"cmp"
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
	main2()
}

type KV struct {
	k int
	v int
}

func main1() {
	nums := make(map[int]int)
	for line := range strings.Lines(string(input)) {
		num, _ := strconv.Atoi(strings.TrimRight(line, "\r\n"))
		nums[num]++
	}

	var kvs []KV
	for k, v := range nums {
		kvs = append(kvs, KV{k, v})
	}
	slices.SortFunc(kvs, func(a, b KV) int {
		return cmp.Compare(b.v, a.v)
	})

	acc := 1
	for _, kv := range kvs[:3] {
		acc *= kv.k
	}

	fmt.Println(acc)
}

func main2() {
	nums := make(map[int]int)
	for line := range strings.Lines(string(input)) {
		num, _ := strconv.Atoi(strings.TrimRight(line, "\r\n"))
		nums[num]++
	}

	var kvs []KV
	for k, v := range nums {
		kvs = append(kvs, KV{k, v})
	}
	slices.SortFunc(kvs, func(a, b KV) int {
		return cmp.Compare(a.v, b.v)
	})

	acc := 1
	for _, kv := range kvs[:3] {
		acc *= kv.k
	}

	fmt.Println(acc)
}
