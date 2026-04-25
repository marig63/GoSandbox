package kata

import (
	"sandbox/kata"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpinWords(t *testing.T) {
	assert.Equal(t, "Welcome", kata.SpinWords("emocleW"))
	assert.Equal(t, "to", kata.SpinWords("to"))
	assert.Equal(t, "CodeWars", kata.SpinWords("sraWedoC"))
	assert.Equal(t, "Hey fellow warriors", kata.SpinWords("Hey wollef sroirraw"))
	assert.Equal(t, "Burgers are my favorite fruit", kata.SpinWords("sregruB are my etirovaf tiurf"))
	assert.Equal(t, "Pizza is the best vegetable", kata.SpinWords("azziP is the best elbategev"))
}
