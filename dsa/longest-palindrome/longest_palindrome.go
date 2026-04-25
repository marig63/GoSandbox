package longest_palindrome

func LongestPalindrome(s string) string {
	return longestPalindrome(s)
}

// Dynamic programming approach

func longestPalindrome(s string) string {

	return ""
}

/*

	// Naive approach O(n*n*n) => O(n3)

	func longestPalindrome(s string) string {

		longestPal := ""
		longestPalSize := 0

		for length := len(s); length > 0; length-- {

			for i := 0; i <= len(s)-length; i++ {

				substring := s[i : i+length]
				if isPalindrome(substring) && len(substring) > longestPalSize {
					longestPal = substring
					longestPalSize = len(substring)
				}

			}

		}

		return longestPal
	}

	func isPalindrome(s string) bool {
		return s == reverseString(s)
	}

	func reverseString(input string) string {
		result := ""

		for _, char := range input {
			result = string(char) + result
		}

		return result
	}

*/
