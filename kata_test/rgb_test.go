package kata

import (
	"sandbox/kata"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRgb(t *testing.T) {
	assert.Equal(t, "000000", kata.RGB(0, 0, 0))
	assert.Equal(t, "010203", kata.RGB(1, 2, 3))
	assert.Equal(t, "FFFFFF", kata.RGB(255, 255, 255))
	assert.Equal(t, "FEFDFC", kata.RGB(254, 253, 252))
	assert.Equal(t, "00FF7D", kata.RGB(-20, 275, 125))
}
