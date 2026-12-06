package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRequireHTTPS(t *testing.T) {
	assert.NoError(t, RequireHTTPS("https://admin.example.com"))
	for _, u := range []string{"http://admin.example.com", "admin.example.com", "https://", ""} {
		assert.Error(t, RequireHTTPS(u), u)
	}
}
