package Palindrome_Number

import (
	"testing"
)

func TestSolution(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  bool
	}{
		{
			name:  "example 1",
			input: 121,
			want:  true,
		},
		{
			name:  "example 2",
			input: -121,
			want:  false,
		},
		{
			name:  "example 3",
			input: 10,
			want:  false,
		},
		{
			name:  "example 4",
			input: 100,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isPalindrome(tt.input)
			if got != tt.want {
				t.Errorf("isPalindrome(%d) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
