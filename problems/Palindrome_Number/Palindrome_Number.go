package Palindrome_Number

import (
	"strconv"
)

func isPalindrome(x int) bool {
	if x < 0 {
		return false
	}
	s := strconv.Itoa(x)
	length := len(s)
	//if length == 2 {
	//	return s[0] == s[1]
	//}
	half := length / 2
	i := 0
	//fmt.Fprintln(os.Stderr, "x", x)
	//fmt.Fprintln(os.Stderr, "half", half)
	for ir := len(s) - 1; ir >= 0 && ir >= half; ir-- {
		//fmt.Fprintln(os.Stderr, "ir", ir, "i", i)
		//fmt.Fprintln(os.Stderr, "s[ir]", string(s[ir]), "s[i]", string(s[i]))
		if s[i] != s[ir] {
			return false
		}
		i++
	}
	return true
}

// https://leetcode.com/problems/palindrome-number/
