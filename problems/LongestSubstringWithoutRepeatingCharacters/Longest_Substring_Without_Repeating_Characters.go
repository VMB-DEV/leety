package LongestSubstringWithoutRepeatingCharacters

func lengthOfLongestSubstring(s string) int {
	if len(s) == 0 {
		return 0
	}
	maxL := 1
	start := 0
	for i := 1; i < len(s); i++ {
		for j := start; j < i; j++ {
			if s[i] == s[j] {
				if i-start > maxL {
					maxL = i - start
				}
				start = j + 1
				break
			}
		}
		if i-start+1 > maxL {
			maxL = i - start + 1
		}
	}
	return maxL
}
