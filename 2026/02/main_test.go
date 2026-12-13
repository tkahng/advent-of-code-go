package main

import (
	"testing"
)

func TestCalculateProgramDistance(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		want  int
	}{
		{
			name:  "example1",
			input: "roygbv",
			want:  11,
		},
		{
			name:  "example2",
			input: "vbgyor",
			want:  30,
		},
		{
			name:  "example3",
			input: "vvvvvv",
			want:  35,
		},
		{
			name:  "actual",
			input: input,
			want:  3686,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateProgramDistance(tt.input)
			if got != tt.want {
				t.Errorf("CalculateProgramDistance() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCalculateProgramMaxDistance(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		want  int
	}{
		{
			name:  "example1",
			input: "vrvbvg",
			want:  33,
		},
		{
			name:  "example2",
			input: "groovyyoyo",
			want:  55,
		},
		{
			name:  "example3",
			input: "roygbvroygbvroygbv",
			want:  103,
		},
		{
			name:  "actual",
			input: input,
			want:  5995,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateProgramMaxDistance(tt.input)
			if got != tt.want {
				t.Errorf("CalculateProgramMaxDistance() = %v, want %v", got, tt.want)
			}
		})
	}
}
