package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
)

func fileOf(t *testing.T, path string) Credentials {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	var c Credentials
	require.NoError(t, json.Unmarshal(b, &c))
	return c
}

func TestCredentials(t *testing.T) {
	creds := &Credentials{Server: "https://admin.example.com", Token: "cli-token"}
	newPath := func(t *testing.T) string { return filepath.Join(t.TempDir(), "lbctl", "credentials.json") }

	t.Run("the token is kept in the keyring and not in the file", func(t *testing.T) {
		keyring.MockInit()
		path := newPath(t)

		insecure, err := creds.Save(path)

		require.NoError(t, err)
		assert.False(t, insecure)
		assert.Equal(t, Credentials{Server: creds.Server}, fileOf(t, path))
		loaded, err := Load(path)
		require.NoError(t, err)
		assert.Equal(t, creds, loaded)
		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	})

	t.Run("without a keyring the token is kept in the file, and that is reported", func(t *testing.T) {
		keyring.MockInitWithError(errors.New("no keyring"))
		path := newPath(t)

		insecure, err := creds.Save(path)

		require.NoError(t, err)
		assert.True(t, insecure)
		assert.Equal(t, *creds, fileOf(t, path))
		loaded, err := Load(path)
		require.NoError(t, err)
		assert.Equal(t, creds, loaded)
	})

	t.Run("a file whose token is gone from the keyring is not logged in", func(t *testing.T) {
		keyring.MockInit()
		path := newPath(t)
		_, err := creds.Save(path)
		require.NoError(t, err)
		require.NoError(t, keyring.Delete(keyringService, creds.Server))

		_, err = Load(path)

		assert.ErrorIs(t, err, ErrNotLoggedIn)
	})

	t.Run("without a file it is not logged in", func(t *testing.T) {
		_, err := Load(newPath(t))

		assert.ErrorIs(t, err, ErrNotLoggedIn)
	})

	t.Run("Delete removes the token and the file, and may be repeated", func(t *testing.T) {
		keyring.MockInit()
		path := newPath(t)
		_, err := creds.Save(path)
		require.NoError(t, err)

		require.NoError(t, creds.Delete(path))
		require.NoError(t, creds.Delete(path))

		_, err = Load(path)
		assert.ErrorIs(t, err, ErrNotLoggedIn)
		_, err = keyring.Get(keyringService, creds.Server)
		assert.ErrorIs(t, err, keyring.ErrNotFound)
	})
}
