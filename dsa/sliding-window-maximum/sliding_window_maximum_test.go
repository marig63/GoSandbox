package sliding_window_maximum

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaxSlidingWindowCase1(t *testing.T) {
	// Given
	nums := []int{1, 3, -1, -3, 5, 3, 6, 7}
	k := 3
	expected := []int{3, 3, 5, 5, 6, 7}

	// When
	actual := MaxSlidingWindow(nums, k)

	// Then
	assert.Equal(t, expected, actual)
}

func TestMaxSlidingWindowCase2(t *testing.T) {
	// Given
	nums := []int{1, -1}
	k := 1
	expected := []int{1, -1}

	// When
	actual := MaxSlidingWindow(nums, k)

	// Then
	assert.Equal(t, expected, actual)
}

func TestMaxSlidingWindowCase3(t *testing.T) {
	// Given
	nums := []int{7, 2, 4}
	k := 2
	expected := []int{7, 4}

	// When
	actual := MaxSlidingWindow(nums, k)

	// Then
	assert.Equal(t, expected, actual)
}

func TestMaxSlidingWindowCase4(t *testing.T) {
	// Given
	nums := []int{1, 3, 1, 2, 0, 5}
	k := 3
	expected := []int{3, 3, 2, 5}

	// When
	actual := MaxSlidingWindow(nums, k)

	// Then
	assert.Equal(t, expected, actual)
}
