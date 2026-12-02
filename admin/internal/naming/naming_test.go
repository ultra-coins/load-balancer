package naming

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalize(t *testing.T) {
	assert.Equal(t, "web server", Normalize(" \tweb server\n"))
}

func TestValidate(t *testing.T) {
	assert.NoError(t, Validate("web"))
	assert.NoError(t, Validate(strings.Repeat("あ", MaxLength)), "the limit counts characters")
	assert.ErrorIs(t, Validate(""), ErrInvalid)
	assert.ErrorIs(t, Validate(" "), ErrInvalid, "blank")
	assert.ErrorIs(t, Validate(" web"), ErrInvalid, "not normalized")
	assert.ErrorIs(t, Validate(strings.Repeat("a", MaxLength+1)), ErrInvalid)
}
