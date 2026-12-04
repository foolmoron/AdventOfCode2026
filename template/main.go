package main

import (
	_ "embed"
	"fmt"
)

//go:embed input.txt
var input string

func main() {
	main1()
	main2()
}

func main1() {
	fmt.Println(input)
}

func main2() {
	fmt.Println(input)
}
