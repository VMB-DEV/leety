package Valid_Parentheses

func isValid(s string) bool {
	currentOpenings := make([]byte, 0)
	lCurrentOpenings := 0
	for _, c := range s {
		//fmt.Fprintln(os.Stderr, "current c ", string(c), c)
		lCurrentOpenings = len(currentOpenings)
		if c == 40 || c == 91 || c == 123 {
			currentOpenings = append(currentOpenings, byte(c))
		} else if c == 41 || c == 93 || c == 125 {
			if lCurrentOpenings == 0 {
				return false
			}
			opening := currentOpenings[lCurrentOpenings-1]
			var matchOpening rune
			switch c {
			case 41:
				matchOpening = 40
			case 93:
				matchOpening = 91
			case 125:
				matchOpening = 123
			}
			if (opening == 40 && c != 41) || (opening == 91 && c != 93) || (opening == 123 && c != 125) || byte(matchOpening) != byte(opening) {
				return false
			}
			currentOpenings = currentOpenings[:lCurrentOpenings-1]
		}
	}
	return len(currentOpenings) == 0
}
