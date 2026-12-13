package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	a := CalculateProgramDistance(input)
	fmt.Println(a)
}

func CalculateProgramDistance(input string) int {
	const ring = "roygbv"
	n := len(ring)
	currIdx, moves := 0, 0
	for i := 0; i < len(input); i++ {
		targetIndex := strings.IndexByte(ring, input[i])
		if targetIndex < 0 {
			continue
		}
		d := (targetIndex-currIdx-1+n)%n + 1
		moves += d
		currIdx = targetIndex
	}
	return moves
}
