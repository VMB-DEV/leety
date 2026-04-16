package Roman_to_Integer

func romanToInt(s string) int {
	sum := 0
	var previous byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == 'V' && previous == byte('I'):
			sum += 3
		case c == 'X' && previous == byte('I'):
			sum += 8
		case c == 'L' && previous == byte('X'):
			sum += 30
		case c == 'C' && previous == byte('X'):
			sum += 80
		case c == 'D' && previous == byte('C'):
			sum += 300
		case c == 'M' && previous == byte('C'):
			sum += 800
		case c == 'I':
			sum += 1
		case c == 'V':
			sum += 5
		case c == 'X':
			sum += 10
		case c == 'L':
			sum += 50
		case c == 'C':
			sum += 100
		case c == 'D':
			sum += 500
		case c == 'M':
			sum += 1000
		}
		previous = c
	}
	return sum
}
