package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateName(t *testing.T) {
	valid := []string{"a", "web-1", "0", strings.Repeat("a", 32)}
	invalid := []string{"", "-a", "a-", "Web", "a.b", "a_b", "あ", " a", strings.Repeat("a", 33)}
	for _, n := range valid {
		assert.NoError(t, ValidateName(n), n)
	}
	for _, n := range invalid {
		assert.ErrorIs(t, ValidateName(n), ErrInvalidName, n)
	}
}
