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

type InputType string

const (
	InputAt      InputType = "at"
	InputFrom    InputType = "from"
	InputBetween InputType = "btwn"
)

var inputRegexes = map[InputType]*regexp.Regexp{
	InputAt:      regexp.MustCompile(`(?<key>\w+) is at (?<numX>\d+),(?<numY>\d+)`),
	InputFrom:    regexp.MustCompile(`(?<key>\w+) is (?<signX>\+|-)(?<numX>\d+),(?<signY>\+|-)(?<numY>\d+) from (?<targetA>\w+)`),
	InputBetween: regexp.MustCompile(`(?<key>\w+) is between (?<targetA>\w+) and (?<targetB>\w+)`),
}

type Node struct {
	key      string
	resolved bool
	x        int
	y        int
}

type EdgeType string

const (
	EdgeFrom    EdgeType = "from"
	EdgeBetween EdgeType = "btwn"
	EdgeExtend  EdgeType = "ext"
)

type Edge struct {
	edgeType EdgeType
	paramX   int
	paramY   int
	targetA  string
	targetB  string
}

func do(n string) {
	toVisit := make([]string, 0)
	nodes := make(map[string]*Node)
	edges := make(map[string][]Edge)
	getNode := func(key string) *Node {
		_, ok := nodes[key]
		if !ok {
			nodes[key] = &Node{
				key: key,
			}
		}
		return nodes[key]
	}
	getEdges := func(key string) []Edge {
		_ = getNode(key)
		_, ok := edges[key]
		if !ok {
			edges[key] = make([]Edge, 0)
		}
		return edges[key]
	}
	addEdge := func(key string, edge Edge) {
		e := getEdges(key)
		e = append(e, edge)
		edges[key] = e
	}
	for line := range strings.Lines(input) {
		chunk := strings.Trim(line, "\r\n")
		for inputType, re := range inputRegexes {
			matches := re.FindStringSubmatch(chunk)
			if matches != nil {
				key := matches[re.SubexpIndex("key")]
				switch inputType {
				case InputAt:
					numX, _ := strconv.Atoi(matches[re.SubexpIndex("numX")])
					numY, _ := strconv.Atoi(matches[re.SubexpIndex("numY")])
					n := getNode(key)
					n.x = numX
					n.y = numY
					toVisit = append(toVisit, key)
				case InputFrom:
					numX, _ := strconv.Atoi(matches[re.SubexpIndex("numX")])
					if matches[re.SubexpIndex("signX")] == "-" {
						numX *= -1
					}
					numY, _ := strconv.Atoi(matches[re.SubexpIndex("numY")])
					if matches[re.SubexpIndex("signY")] == "-" {
						numY *= -1
					}
					targetA := matches[re.SubexpIndex("targetA")]
					addEdge(key, Edge{
						edgeType: EdgeFrom,
						targetA:  targetA,
						paramX:   numX,
						paramY:   numY,
					})
					addEdge(targetA, Edge{
						edgeType: EdgeFrom,
						targetA:  key,
						paramX:   -numX,
						paramY:   -numY,
					})
				case InputBetween:
					targetA := matches[re.SubexpIndex("targetA")]
					targetB := matches[re.SubexpIndex("targetB")]
					addEdge(key, Edge{
						edgeType: EdgeBetween,
						targetA:  targetA,
						targetB:  targetB,
					})
					addEdge(key, Edge{
						edgeType: EdgeBetween,
						targetA:  targetB,
						targetB:  targetA,
					})
					addEdge(targetA, Edge{
						edgeType: EdgeExtend,
						targetA:  targetB,
						targetB:  key,
					})
					addEdge(targetB, Edge{
						edgeType: EdgeExtend,
						targetA:  targetA,
						targetB:  key,
					})
				}
			}
		}
	}

	// 2nd pass to calculate extra equal nodes
	extras := make([]struct {
		key  string
		edge Edge
	}, 0)
	for key1 := range nodes {
		for key2 := range nodes {
			if key1 == key2 {
				continue
			}
			for _, edge1 := range getEdges(key1) {
				for _, edge2 := range getEdges(key2) {
					if edge1 == edge2 {
						extras = append(extras, struct {
							key  string
							edge Edge
						}{
							key: key1,
							edge: Edge{
								edgeType: EdgeFrom,
								targetA:  key2,
								paramX:   0,
								paramY:   0,
							},
						})
					}
				}
			}
		}
	}
	for _, extra := range extras {
		addEdge(extra.key, extra.edge)
	}

	for len(toVisit) > 0 {
		item := getNode(toVisit[0])
		toVisit = toVisit[1:]
		if item.resolved {
			continue
		}
		for _, edge := range getEdges(item.key) {
			switch edge.edgeType {
			case EdgeFrom:
				targetA := getNode(edge.targetA)
				if targetA.resolved {
					item.x = targetA.x + edge.paramX
					item.y = targetA.y + edge.paramY
				}
			case EdgeBetween:
				targetA := getNode(edge.targetA)
				targetB := getNode(edge.targetB)
				if targetA.resolved && targetB.resolved {
					item.x = (targetA.x + targetB.x) / 2
					item.y = (targetA.y + targetB.y) / 2
				}
			case EdgeExtend:
				targetA := getNode(edge.targetA)
				targetB := getNode(edge.targetB)
				if targetA.resolved && targetB.resolved {
					item.x = -targetA.x + 2*targetB.x
					item.y = -targetA.y + 2*targetB.y
				}
			}
		}
		if item.x != 0 && item.y != 0 {
			item.resolved = true
		}
		if item.resolved {
			for _, edge := range getEdges(item.key) {
				if edge.targetA != "" {
					toVisit = append(toVisit, edge.targetA)
				}
				if edge.targetB != "" {
					toVisit = append(toVisit, edge.targetB)
				}
			}
		}
	}

	node := getNode(n)
	fmt.Println(node.resolved)
	fmt.Print(node.x)
	fmt.Print(",")
	fmt.Println(node.y)

	count := 0
	for _, node := range nodes {
		if node.resolved {
			count++
		}
	}
	fmt.Println(count)

	// v := make([]struct {
	// 	s string
	// 	b string
	// }, 0)
	// v = append(v, struct {
	// 	s string
	// 	b string
	// }{
	// 	s: "X",
	// 	b: "",
	// })
	// already := make(map[string]struct{})
	// for len(v) > 0 {
	// 	s := v[len(v)-1]
	// 	v = v[:len(v)-1]
	// 	key := s.s
	// 	_, ok := already[key]
	// 	if ok {
	// 		continue
	// 	}
	// 	item := getNode(key)
	// 	fmt.Println(s.b, item)
	// 	already[key] = struct{}{}
	// 	if item.resolved {
	// 		continue
	// 	}
	// 	for _, edge := range getEdges(key) {
	// 		fmt.Println(s.b, edge)
	// 		if edge.targetA != "" {
	// 			v = append(v, struct {
	// 				s string
	// 				b string
	// 			}{
	// 				s: edge.targetA,
	// 				b: s.b + " ",
	// 			})
	// 		}
	// 		if edge.targetB != "" {
	// 			v = append(v, struct {
	// 				s string
	// 				b string
	// 			}{
	// 				s: edge.targetB,
	// 				b: s.b + " ",
	// 			})
	// 		}
	// 	}
	// }
}

func main1() {
	// do("SHOVEL")
}

func main2() {
	do("X")
}
