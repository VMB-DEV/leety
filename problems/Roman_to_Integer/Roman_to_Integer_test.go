package Roman_to_Integer

import "testing"

func TestSolution(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "exemple 1",
			input: "III",
			want:  3,
		},
		{
			name:  "exemple 2",
			input: "LVIII",
			want:  58,
		},
		{
			name:  "exemple 3",
			input: "MCMXCIV",
			want:  1994,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := romanToInt(tt.input)
			if got != tt.want {
				t.Errorf("isValid(\"%s\") = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
