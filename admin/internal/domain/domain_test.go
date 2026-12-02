package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateName(t *testing.T) {
	valid := []string{"a", "web-1", "0", "a-b-c", "a--b", "xn-a", strings.Repeat("a", MaxNameLength)}
	invalid := []string{"", "-a", "a-", "Web", "a.b", "a_b", "あ", " a", "xn--abc", strings.Repeat("a", MaxNameLength+1)}
	for _, n := range valid {
		assert.NoError(t, ValidateName(n), n)
	}
	for _, n := range invalid {
		assert.ErrorIs(t, ValidateName(n), ErrInvalidName, n)
	}
}
