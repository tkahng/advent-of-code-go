package main

import (
	"bufio"
	"embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input embed.FS

const sampleInput = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

func main() {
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
