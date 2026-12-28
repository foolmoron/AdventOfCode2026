package main

import (
	_ "embed"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	main1()
	main2()
}

type NodeType string

const (
	NodeAt      NodeType = "at"
	NodeFrom    NodeType = "from"
	NodeBetween NodeType = "btwn"
)

var nodeRegexes = map[NodeType]*regexp.Regexp{
	NodeAt:      regexp.MustCompile(`(?<key>\w+) is at (?<numX>\d+),(?<numY>\d+)`),
	NodeFrom:    regexp.MustCompile(`(?<key>\w+) is (?<signX>\+|-)(?<numX>\d+),(?<signY>\+|-)(?<numY>\d+) from (?<targetA>\w+)`),
	NodeBetween: regexp.MustCompile(`(?<key>\w+) is between (?<targetA>\w+) and (?<targetB>\w+)`),
}

type Node struct {
	nodeType NodeType
	targetA  string
	targetB  string
	paramX   int
	paramY   int
}

func do(n string) {
	nodes := make(map[string]Node)
	for line := range strings.Lines(input) {
		chunk := strings.Trim(line, "\r\n")
		for nodeType, re := range nodeRegexes {
			matches := re.FindStringSubmatch(chunk)
			if matches != nil {
				key := matches[re.SubexpIndex("key")]
				switch nodeType {
				case NodeAt:
					numX, _ := strconv.Atoi(matches[re.SubexpIndex("numX")])
					numY, _ := strconv.Atoi(matches[re.SubexpIndex("numY")])
					nodes[key] = Node{
						nodeType: nodeType,
						paramX:   numX,
						paramY:   numY,
					}
				case NodeFrom:
					numX, _ := strconv.Atoi(matches[re.SubexpIndex("numX")])
					if matches[re.SubexpIndex("signX")] == "-" {
						numX *= -1
					}
					numY, _ := strconv.Atoi(matches[re.SubexpIndex("numY")])
					if matches[re.SubexpIndex("signY")] == "-" {
						numY *= -1
					}
					nodes[key] = Node{
						nodeType: nodeType,
						paramX:   numX,
						paramY:   numY,
						targetA:  matches[re.SubexpIndex("targetA")],
					}
				case NodeBetween:
					nodes[key] = Node{
						nodeType: nodeType,
						targetA:  matches[re.SubexpIndex("targetA")],
						targetB:  matches[re.SubexpIndex("targetB")],
					}
				}
			}
		}
	}

	var eval func(n Node) (int, int)
	eval = func(n Node) (int, int) {
		switch n.nodeType {
		case NodeAt:
			return n.paramX, n.paramY
		case NodeFrom:
			x, y := eval(nodes[n.targetA])
			return n.paramX + x, n.paramY + y
		case NodeBetween:
			xA, yA := eval(nodes[n.targetA])
			xB, yB := eval(nodes[n.targetB])
			return (xA + xB) / 2, (yA + yB) / 2
		}
		return 0, 0
	}

	nX, nY := eval(nodes[n])
	fmt.Print(nX)
	fmt.Print(",")
	fmt.Println(nY)
}

func main1() {
	do("SHOVEL")
}

func main2() {
	do("QJWK")
}
