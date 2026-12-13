package main

import (
	_ "embed"
	"fmt"
	"regexp"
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

type CommandType string

const (
	CommandUnknown CommandType = ""
	CommandAppend  CommandType = "A"
	CommandMult    CommandType = "*"
	CommandDiv     CommandType = "/"
	CommandMap     CommandType = ">"
	CommandOct     CommandType = "&"
	CommandBksp    CommandType = "!"
)

var commandRegexes = map[CommandType]*regexp.Regexp{
	CommandAppend: regexp.MustCompile(`\[(?<arg1>\d)\]`),
	CommandMult:   regexp.MustCompile(`\[\*(?<arg1>\d)\]`),
	CommandDiv:    regexp.MustCompile(`\[\/(?<arg1>\d)\]`),
	CommandMap:    regexp.MustCompile(`\[(?<arg1>\d)->(?<arg2>\d)\]`),
	CommandOct:    regexp.MustCompile(`\[oct\]`),
	CommandBksp:   regexp.MustCompile(`\[bksp\]`),
}

type Command struct {
	cType CommandType
	arg1  int
	arg2  int
}

func getOrZero[T any](arr []T, i int) T {
	if i >= 0 && i < len(arr) {
		return arr[i]
	}
	var zero T
	return zero
}

func main1() {
	split := strings.Split(input, " ")
	cmds := make([]Command, 0, len(split))
	for s := range split {
		chunk := strings.TrimSpace(split[s])
		for cType, re := range commandRegexes {
			matches := re.FindStringSubmatch(chunk)
			if matches != nil {
				arg1, _ := strconv.Atoi(getOrZero(matches, re.SubexpIndex("arg1")))
				arg2, _ := strconv.Atoi(getOrZero(matches, re.SubexpIndex("arg2")))
				cmds = append(cmds, Command{
					cType: cType,
					arg1:  arg1,
					arg2:  arg2,
				})
				break
			}
		}
	}

	nums := make(map[int]struct{})

	var dfs func(digits []int, cmd Command, depth int, depthMax int)
	dfs = func(digits []int, cmd Command, depth int, depthMax int) {
		if depth > depthMax {
			return
		}

		switch cmd.cType {
		case CommandAppend:
			digits = append(digits, cmd.arg1)
		case CommandMult:
			num := 0
			pow := 1
			for _, d := range slices.Backward(digits) {
				num += d * pow
				pow *= 10
			}

			num *= cmd.arg1

			digits = make([]int, 0)
			for ; num > 0; num /= 10 {
				digits = slices.Insert(digits, 0, num%10)
			}
		case CommandDiv:
			num := 0
			pow := 1
			for _, d := range slices.Backward(digits) {
				num += d * pow
				pow *= 10
			}

			num /= cmd.arg1

			digits = make([]int, 0)
			for ; num > 0; num /= 10 {
				digits = slices.Insert(digits, 0, num%10)
			}
		case CommandMap:
			for i := range digits {
				if digits[i] == cmd.arg1 {
					digits[i] = cmd.arg2
				}
			}
		case CommandOct:
			num := 0
			pow := 1
			for _, d := range slices.Backward(digits) {
				num += d * pow
				pow *= 10
			}

			digits = make([]int, 0)
			for ; num > 0; num /= 8 {
				digits = slices.Insert(digits, 0, num%8)
			}
		case CommandBksp:
			if len(digits) > 0 {
				digits = digits[:len(digits)-1]
			} else {
				digits = make([]int, 1, 10)
			}
		}

		// for range depth - 1 {
		// 	fmt.Print("  ")
		// }
		// fmt.Println(cmd, digits)
		num := 0
		pow := 1
		for _, d := range slices.Backward(digits) {
			num += d * pow
			pow *= 10
		}
		// _, e := nums[num]
		// if !e {
		// 	fmt.Println(num)
		// }
		nums[num] = struct{}{}

		for _, cmd := range cmds {
			dfs(slices.Clone(digits), cmd, depth+1, depthMax)
		}
	}

	var zeroCmd Command
	dfs(make([]int, 1, 10), zeroCmd, 0, 3)

	sum := 0
	for num := range nums {
		sum += num
	}
	fmt.Println(sum)
}

func main2() {
	fmt.Println(input)
}
