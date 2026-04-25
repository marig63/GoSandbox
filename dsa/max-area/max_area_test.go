package max_area

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidPalindromeCase0(t *testing.T) {
	// Given
	height := []int{1, 8, 6, 2, 5, 4, 8, 3, 7}
	expectedOutput := 49

	// When
	result := MaxArea(height)

	// Then
	assert.Equal(t, expectedOutput, result)
}

func TestValidPalindromeCase1(t *testing.T) {
	// Given
	height := []int{1, 1}
	expectedOutput := 1

	// When
	result := MaxArea(height)

	// Then
	assert.Equal(t, expectedOutput, result)
}
