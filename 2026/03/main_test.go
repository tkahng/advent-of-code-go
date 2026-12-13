package main

import (
	"testing"
)

const example1square1 = `#...#
.....
.....
.....
#...#`

const example1square2 = `#.###
.##.#
##.##
.#.#.
.##.#`

const example2square1 = `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`

const example5square1 = `#.#.#
.....
#.#.#
.....
#.#.#`

const example30square1 = `#####
#####
#####
#####
#####`

func TestFindSquares(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		want  int
	}{
		{
			name:  "example 1 square - 1",
			input: example1square1,
			want:  1,
		},
		{
			name:  "example 1 square - 2",
			input: example1square2,
			want:  1,
		},
		{
			name:  "example 2 square - 1",
			input: example2square1,
			want:  2,
		},
		{
			name:  "example 5 square - 1",
			input: example5square1,
			want:  5,
		},
		{
			name:  "example 30 square - 1",
			input: example30square1,
			want:  30,
		},
		{
			name:  "actual",
			input: input,
			want:  336,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FindSquares(tt.input)
			if got != tt.want {
				t.Errorf("FindSquares() = %v, want %v", got, tt.want)
			}
		})
	}
}
