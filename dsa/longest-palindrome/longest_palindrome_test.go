package longest_palindrome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLongestPalindromeCase1(t *testing.T) {
	// Given
	input := "babad"
	expectedOutput := "bab"

	// When
	result := LongestPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}

func TestLongestPalindromeCase2(t *testing.T) {
	// Given
	input := "cbbd"
	expectedOutput := "bb"

	// When
	result := LongestPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}

func TestLongestPalindromeCase3(t *testing.T) {
	// Given
	input := "a"
	expectedOutput := "a"

	// When
	result := LongestPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}

func TestLongestPalindromeCase4(t *testing.T) {
	// Given
	input := "ac"
	expectedOutput := "a"

	// When
	result := LongestPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}

func TestLongestPalindromeCase5(t *testing.T) {
	// Given
	input := "ccd"
	expectedOutput := "cc"

	// When
	result := LongestPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}

func TestLongestPalindromeCase6(t *testing.T) {
	// Given
	input := "xyzbabad"
	expectedOutput := "bab"

	// When
	result := LongestPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}
