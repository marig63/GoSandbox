package kata

import (
	"sandbox/kata"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDuplicateCount(t *testing.T) {
	assert.Equal(t, 0, kata.DuplicateCount("abcde"))
	assert.Equal(t, 2, kata.DuplicateCount("aabbcde"))
	assert.Equal(t, 2, kata.DuplicateCount("aabBcde"))
	assert.Equal(t, 1, kata.DuplicateCount("indivisibility"))
	assert.Equal(t, 2, kata.DuplicateCount("Indivisibilities"))
	assert.Equal(t, 2, kata.DuplicateCount("aA11"))
	assert.Equal(t, 2, kata.DuplicateCount("ABBA"))
}
