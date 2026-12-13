package main

import (
	_ "embed"
	"fmt"
)

//go:embed input.txt
var input string

func main() {
	a := CalculateProgramDistance(input)
	fmt.Println(a)
}

func CalculateProgramDistance(input string) int {
	return 0
}
