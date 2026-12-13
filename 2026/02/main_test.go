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
			name:  "example",
			input: "roygbv",
			want:  11,
		},
		{
			name:  "example",
			input: "vbgyor",
			want:  30,
		},
		{
			name:  "example",
			input: "vvvvvv",
			want:  35,
		},
		{
			name:  "actual",
			input: input,
			want:  3268,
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
