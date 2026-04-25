package valid_palindrome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidPalindromeCase0(t *testing.T) {
	// Given
	input := "asdsa"
	expectedOutput := true

	// When
	result := ValidPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}

func TestValidPalindromeCase1(t *testing.T) {
	// Given
	input := "A man, a plan, a canal: Panama"
	expectedOutput := true

	// When
	result := ValidPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}

func TestValidPalindromeCase2(t *testing.T) {
	// Given
	input := "race a car"
	expectedOutput := false

	// When
	result := ValidPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}

func TestValidPalindromeCase3(t *testing.T) {
	// Given
	input := " "
	expectedOutput := true

	// When
	result := ValidPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}

func TestValidPalindromeCase4(t *testing.T) {
	// Given
	input := ",; W;:GlG:;l ;,"
	expectedOutput := false

	// When
	result := ValidPalindrome(input)

	// Then
	assert.Equal(t, expectedOutput, result)
}
