package LongestSubstringWithoutRepeatingCharacters

func lengthOfLongestSubstring(s string) int {
	if len(s) == 0 {
		return 0
	}
	maxL := 1
	subS := string(s[0])
	breaked := false
	for i := 1; i < len(s); i++ {
		for j := 0; j < len(subS); j++ {
			if s[i] == subS[j] {
				if len(subS) > maxL {
					maxL = len(subS)
				}
				if j+1 != len(subS) {
					subS = subS[j+1:] + string(s[i])
				} else {
					subS = string(subS[j])
				}
				breaked = true
				break
			}
		}
		if breaked {
			breaked = false
			continue
		}
		subS += string(s[i])
	}
	if len(subS) > maxL {
		return len(subS)
	}
	return maxL
}
