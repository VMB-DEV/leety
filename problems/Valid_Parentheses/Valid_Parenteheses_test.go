package Valid_Parentheses

import (
	"testing"
)

func TestSolution(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "exemple 1",
			input: "()",
			want:  true,
		},
		{
			name:  "exemple 2",
			input: "()[]{}",
			want:  true,
		},
		{
			name:  "exemple 3",
			input: "(]",
			want:  false,
		},
		{
			name:  "exemple 4",
			input: "([])",
			want:  true,
		},
		{
			name:  "exemple 5",
			input: "([)]",
			want:  false,
		},
		{
			name:  "exemple 6",
			input: "]",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValid(tt.input)
			if got != tt.want {
				t.Errorf("isValid(\"%s\") = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
