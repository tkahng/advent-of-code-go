package main

import "testing"

const test_input = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestDustyShed(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		top   bool
		want  int
	}{
		{
			"sample test",
			test_input,
			true,
			186276,
		},
		{
			"sample test bottom",
			test_input,
			false,
			193050,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DustyShed(tt.input, tt.top)
			if got != tt.want {
				t.Errorf("DustyShed() = %v, want %v", got, tt.want)
			}
		})
	}
}
