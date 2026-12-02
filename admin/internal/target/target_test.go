package target

import (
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
		{"ipv6", "::1", 80, true},
		{"lowest port", "10.0.0.1", 1, true},
		{"highest port", "10.0.0.1", 65535, true},
		{"port zero", "10.0.0.1", 0, false},
		{"port too large", "10.0.0.1", 65536, false},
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
	assert.ErrorIs(t, Group{}.Validate(), ErrInvalidName)
}
