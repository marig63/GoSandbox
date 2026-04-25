package kata

import (
	"sandbox/kata"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	result := kata.RangeExtraction([]int{-6, -3, -2, -1, 0, 1, 3, 4, 5, 7, 8, 9, 10, 11, 14, 15, 17, 18, 19, 20})
	assert.Equal(
		t,
		"-6,-3-1,3-5,7-11,14,15,17-20",
		result,
	)
}

// "0,1,2,3,4,5"
