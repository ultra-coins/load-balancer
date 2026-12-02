package target

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTargetValidate(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		port int
		ok   bool
	}{
		{"ipv4", "10.0.0.1", 8080, true},
		{"lowest port", "10.0.0.1", 1, true},
		{"highest port", "10.0.0.1", 65535, true},
		{"port zero", "10.0.0.1", 0, false},
		{"port too large", "10.0.0.1", 65536, false},
		{"ipv6", "::1", 80, false},
		{"ipv4-mapped ipv6", "::ffff:10.0.0.1", 80, false},
		{"not an ip", "example.com", 80, false},
		{"empty ip", "", 80, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Target{IP: tt.ip, Port: tt.port}.Validate()
			if tt.ok {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, ErrInvalidAddress)
			}
		})
	}
}

func TestGroupValidate(t *testing.T) {
	assert.NoError(t, Group{Name: "web"}.Validate())
	assert.NoError(t, Group{Name: strings.Repeat("あ", MaxNameLength)}.Validate(), "the limit counts characters")
	assert.ErrorIs(t, Group{}.Validate(), ErrInvalidName)
	assert.ErrorIs(t, Group{Name: " \t"}.Validate(), ErrInvalidName, "blank")
	assert.ErrorIs(t, Group{Name: strings.Repeat("a", MaxNameLength+1)}.Validate(), ErrInvalidName)
}

func TestValidateGroup(t *testing.T) {
	a := Target{IP: "10.0.0.1", Port: 80}

	assert.NoError(t, ValidateGroup("web", []Target{a, {IP: "10.0.0.1", Port: 81}, {IP: "10.0.0.2", Port: 80}}))
	assert.ErrorIs(t, ValidateGroup("", nil), ErrInvalidName)
	assert.ErrorIs(t, ValidateGroup("web", []Target{a, {IP: "x", Port: 80}}), ErrInvalidAddress)
	assert.ErrorIs(t, ValidateGroup("web", []Target{a, a}), ErrDuplicateTarget)
}
