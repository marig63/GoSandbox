package kata_test

import (
	"testing"

	"sandbox/kata"

	"github.com/stretchr/testify/assert"
)

func TestTwoSum_Example1(t *testing.T) {
	// Given
	nums := []int{2, 7, 11, 15}
	target := 9

	// When
	result := kata.TwoSum(nums, target)

	// Then
	assert.Equal(t, []int{0, 1}, result, "Should return indices [0,1] because nums[0] + nums[1] = 2 + 7 = 9")
}

func TestTwoSum_Example2(t *testing.T) {
	// Given
	nums := []int{3, 2, 4}
	target := 6

	// When
	result := kata.TwoSum(nums, target)

	// Then
	assert.Equal(t, []int{1, 2}, result, "Should return indices [1,2] because nums[1] + nums[2] = 2 + 4 = 6")
}

func TestTwoSum_Example3(t *testing.T) {
	// Given
	nums := []int{3, 3}
	target := 6

	// When
	result := kata.TwoSum(nums, target)

	// Then
	assert.Equal(t, []int{0, 1}, result, "Should return indices [0,1] because nums[0] + nums[1] = 3 + 3 = 6")
}

func TestTwoSum_NegativeNumbers(t *testing.T) {
	// Given
	nums := []int{-1, -2, -3, -4, -5}
	target := -8

	// When
	result := kata.TwoSum(nums, target)

	// Then
	assert.Equal(t, []int{2, 4}, result, "Should handle negative numbers correctly")
}

func TestTwoSum_ZeroTarget(t *testing.T) {
	// Given
	nums := []int{-3, 4, 3, 90}
	target := 0

	// When
	result := kata.TwoSum(nums, target)

	// Then
	assert.Equal(t, []int{0, 2}, result, "Should return indices for zero target")
}

func TestTwoSum_LargeNumbers(t *testing.T) {
	// Given
	nums := []int{1000000, 2000000, 3000000}
	target := 5000000

	// When
	result := kata.TwoSum(nums, target)

	// Then
	assert.Equal(t, []int{1, 2}, result, "Should handle large numbers")
	assert.Len(t, result, 2, "Should return exactly 2 indices")
}
