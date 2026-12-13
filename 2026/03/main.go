package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

type Position struct{ R, C int }

func main() {
	out := FindSquares(input)
	fmt.Println(out)
}

func FindSquares(input string) int {
	grid := parseGrid(input)
	if len(grid) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	// every square is set by its top-left corner (r, c) and its side length k
	count := 0
	for r := range rows {
		for c := range cols {
			// skip if not tree
			if grid[r][c] != '#' {
				continue
			}
			// since we start from the corner we start moving k distance until we reach the end of grid
			maxK := min(rows-r, cols-c)
			// k+r < rows && k+c < cols
			for k := 1; k < maxK; k++ {
				if grid[r][c+k] == '#' && grid[r+k][c] == '#' && grid[r+k][c+k] == '#' {
					count++
				}
			}
		}
	}
	return count
}

func parseGrid(input string) []string {
	if len(input) == 0 {
		return nil
	}
	grid := make([]string, 0)
	sc := bufio.NewScanner(strings.NewReader(input))
	for sc.Scan() {
		txt := sc.Text()
		if txt != "" {
			grid = append(grid, sc.Text())
		}
	}
	if err := sc.Err(); err != nil {
		panic(fmt.Errorf("error during scanning input: %w", err))
	}
	return grid
}
