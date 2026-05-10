package LongestSubstringWithoutRepeatingCharacters

import (
	"testing"
)

func TestSolution(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example 1",
			input: "abcabcbb",
			want:  3,
		},
		{
			name:  "example 2",
			input: "bbbbb",
			want:  1,
		},
		{
			name:  "example 3",
			input: "pwwkew",
			want:  3,
		},
		{
			name:  "example 4",
			input: "",
			want:  0,
		},
		{
			name:  "example 5",
			input: "au",
			want:  2,
		},
		{
			name:  "example 6",
			input: "dvdf",
			want:  3,
		},
		{
			name:  "example 7",
			input: "aabaab!bb",
			want:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := lengthOfLongestSubstring(tt.input)
			if got != tt.want {
				t.Errorf("lengthOfLongestSubstring(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
