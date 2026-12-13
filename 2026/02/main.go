package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	a := CalculateProgramMaxDistance(input)
	fmt.Println(a)
}

func CalculateProgramDistance(input string) int {
	const ring = "roygbv"
	ringSize := len(ring)
	currIdx, moves := 0, 0
	for i := 0; i < len(input); i++ {
		targetIdx := strings.IndexByte(ring, input[i])
		if targetIdx < 0 {
			continue
		}
		d := (targetIdx-currIdx-1+ringSize)%ringSize + 1
		moves += d
		currIdx = targetIdx
	}
	return moves
}

func CalculateProgramMaxDistance(program string) int {
	const ring = "roygbv"
	n := len(ring)
	var counts [6]int
	for i := 0; i < len(program); i++ {
		if p := strings.IndexByte(ring, program[i]); p >= 0 {
			counts[p]++
		}
	}

	curr, moves := 0, 0
	for range n {
		best, bestD := -1, 0
		for p := range n {
			if counts[p] == 0 {
				continue
			}
			if d := (p-curr-1+n)%n + 1; d > bestD {
				best = p
				bestD = d
			}
		}
		if best < 0 {
			break
		}
		moves += bestD + (counts[best]-1)*n
		counts[best] = 0
		curr = best
	}
	return moves
}
