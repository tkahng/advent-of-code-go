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

const rotatedExample1square1 = `#...#
.....
.....
.....
#...#`

const rotatedExample1square2 = `.#...
....#
.....
#....
...#.`

const rotatedExample1square3 = `..#..
.....
#...#
.....
..#..`

const rotatedExample1square4 = `....#..
.......
#......
.......
......#
.......
..#....`

const rotatedExample6square1 = `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`

const rotatedExample6square2 = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

const rotatedExample5square1 = `#.###
.##.#
##.##
.#.#.
.##.#`

const rotatedExample196square1 = `#######
#######
#######
#######
#######
#######
#######`

func TestFindRotatedSquares(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		want  int
	}{
		{
			name:  "example 1 square - 1",
			input: rotatedExample1square1,
			want:  1,
		},
		{
			name:  "example 1 square - 2",
			input: rotatedExample1square2,
			want:  1,
		},
		{
			name:  "example 1 square - 3",
			input: rotatedExample1square3,
			want:  1,
		},
		{
			name:  "example 1 square - 4",
			input: rotatedExample1square4,
			want:  1,
		},
		{
			name:  "example 6 square - 1",
			input: rotatedExample6square1,
			want:  6,
		},
		{
			name:  "example 6 square - 2",
			input: rotatedExample6square2,
			want:  6,
		},
		{
			name:  "example 5 square - 1",
			input: rotatedExample5square1,
			want:  5,
		},
		{
			name:  "example 196 square - 1",
			input: rotatedExample196square1,
			want:  196,
		},
		{
			name:  "actual",
			input: input,
			want:  1548,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FindRotatedSquares(tt.input)
			if got != tt.want {
				t.Errorf("FindRotatedSquares() = %v, want %v", got, tt.want)
			}
		})
	}
}
