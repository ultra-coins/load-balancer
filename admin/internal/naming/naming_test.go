package naming

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidate(t *testing.T) {
	assert.NoError(t, Validate("web"))
	assert.NoError(t, Validate(strings.Repeat("あ", MaxLength)), "the limit counts characters")
	assert.ErrorIs(t, Validate(""), ErrInvalid)
	assert.ErrorIs(t, Validate(" "), ErrInvalid, "blank")
	assert.ErrorIs(t, Validate(" web"), ErrInvalid, "not normalized")
	assert.ErrorIs(t, Validate(strings.Repeat("a", MaxLength+1)), ErrInvalid)
	assert.NoError(t, Validate("web\u3000server"), "a space inside is allowed")
	assert.ErrorIs(t, Validate("\u200b"), ErrInvalid, "zero-width")
	assert.ErrorIs(t, Validate("web\nserver"), ErrInvalid, "control")
}
