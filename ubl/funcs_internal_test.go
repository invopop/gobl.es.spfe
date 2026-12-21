package ubl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNegateNumber(t *testing.T) {
	for in, want := range map[string]string{
		"5.00":    "-5.00",
		"-5.00":   "5.00",
		"+5.00":   "-5.00",
		" 5.00 ":  "-5.00",
		" +0.00 ": "0.00",
	} {
		assert.Equal(t, want, negateNumber(in), in)
	}
}

func TestNormalizeNumeric(t *testing.T) {
	for in, want := range map[string]string{
		".5":    "0.5",
		"-.5":   "-0.5",
		" 1.5 ": "1.5",
		"+5.00": "5.00",
		"+.5":   "0.5",
	} {
		assert.Equal(t, want, normalizeNumeric(in), in)
	}
}
