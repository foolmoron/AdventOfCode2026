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
	main2()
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
	CommandAppend: regexp.MustCompile(`\[(?<arg1>\d+)\]`),
	CommandMult:   regexp.MustCompile(`\[\*(?<arg1>\d+)\]`),
	CommandDiv:    regexp.MustCompile(`\[\/(?<arg1>\d+)\]`),
	CommandMap:    regexp.MustCompile(`\[(?<arg1>\d+)->(?<arg2>\d+)\]`),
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

func do(digitsMax int, depthMax int) {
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
	numStrs := make(map[string]struct{})

	var dfs func(digits []int, cmd Command, depth int)
	dfs = func(digits []int, cmd Command, depth int) {
		if depth > depthMax {
			return
		}

		digitsPrev := slices.Clone(digits)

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
			}
		}

		for len(digits) < 1 {
			digits = slices.Insert(digits, 0, 0)
		}
		if digitsMax > 0 && len(digits) > digitsMax {
			digits = digitsPrev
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

		nums[num] = struct{}{}

		if digitsMax > 0 {
			var numStrB strings.Builder
			for _, d := range digits {
				numStrB.WriteString(strconv.Itoa(d))
			}
			numStr := numStrB.String()
			_, alreadyReached := numStrs[numStr]
			if alreadyReached {
				return
			}
			numStrs[numStr] = struct{}{}
		}

		for _, cmd := range cmds {
			dfs(slices.Clone(digits), cmd, depth+1)
		}
	}

	var zeroCmd Command
	dfs([]int{0}, zeroCmd, 0)

	sum := 0
	for num := range nums {
		sum += num
	}
	fmt.Println(sum)
}

func main1() {
	do(-1, 3)
}

func main2() {
	do(4, 9999)
}
