package valid_palindrome

import "strings"

func ValidPalindrome(s string) bool {
	return isPalindrome(s)
}

func isPalindrome(s string) bool {

	s = normalizeAlphaNumASCII(s)

	// if the string is empty or size 1, it is a palindrome
	if len(s) <= 1 {
		return true
	}

	var leftPointer, rightPointer int

	// initialize the two pointers depending if size is even or odd
	if len(s)%2 == 0 { // size is even
		leftPointer = (len(s) / 2) - 1
		rightPointer = len(s) / 2
	} else { // size is odd
		leftPointer = (len(s) / 2) - 1
		rightPointer = (len(s) / 2) + 1
	}

	for i := 0; i < len(s)/2; i++ {

		// check each pair are equal, if a not matching pair is found, we return false
		if s[leftPointer] != s[rightPointer] {
			return false
		}

		leftPointer--
		rightPointer++
	}

	return true
}

func normalizeAlphaNumASCII(s string) string {
	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); i++ {
		c := s[i]

		// lowercase ASCII letters
		if c >= 'A' && c <= 'Z' {
			c = c + ('a' - 'A') // convert to the corresponding lower case
		}

		// keep only [a-z0-9]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteByte(c)
		}
	}

	return b.String()
}
