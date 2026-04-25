package kata_test

import (
	"sandbox/kata"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNumberToString(t *testing.T) {
	assert.Equal(t, "67", kata.NumberToString(67))
	assert.Equal(t, "79585", kata.NumberToString(79585))
	assert.Equal(t, "79585", kata.NumberToString(79585))
	assert.Equal(t, "3", kata.NumberToString(3))
	assert.Equal(t, "-1", kata.NumberToString(-1))
	assert.Equal(t, "0", kata.NumberToString(0))
}
