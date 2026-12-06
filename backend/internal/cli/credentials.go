package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/zalando/go-keyring"
)

// commandName is the name of the CLI.
const commandName = "lbctl"

// keyringService is the service the tokens are kept under in the keyring, one
// per server.
const keyringService = "load-balancer-cli"

// keyringTimeout is how long a keyring call may take, such as one waiting for
// the user to unlock the keyring.
const keyringTimeout = 60 * time.Second

// ErrNotLoggedIn is returned when there are no stored credentials.
var ErrNotLoggedIn = errors.New("not logged in; run `" + commandName + " login`")

// Credentials are what a login leaves: the bearer token of the API session
// admin issued.
type Credentials struct {
	Server string `json:"server"`
	// Token is kept in the keyring, and in the file only when there is none.
	Token string `json:"token,omitempty"`
}

// DefaultPath is where the credentials file is kept.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, commandName, "credentials.json"), nil
}

// Load reads the credentials at path, or returns ErrNotLoggedIn.
func Load(path string) (*Credentials, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotLoggedIn
	}
	if err != nil {
		return nil, err
	}
	var c Credentials
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if c.Token != "" {
		return &c, nil
	}
	c.Token, err = withTimeout(func() (string, error) { return keyring.Get(keyringService, c.Server) })
	if errors.Is(err, keyring.ErrNotFound) {
		return nil, ErrNotLoggedIn
	}
	if err != nil {
		return nil, fmt.Errorf("reading the token from the keyring: %w", err)
	}
	return &c, nil
}

// Save keeps the token in the keyring and the server at path, readable by the
// user only. Without a usable keyring the token goes to the file too, and
// insecure is true.
func (c *Credentials) Save(path string) (insecure bool, err error) {
	stored := *c
	_, kerr := withTimeout(func() (struct{}, error) {
		return struct{}{}, keyring.Set(keyringService, c.Server, c.Token)
	})
	if kerr == nil {
		stored.Token = ""
	} else {
		insecure = true
	}
	b, err := json.Marshal(stored)
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, err
	}
	return insecure, os.WriteFile(path, b, 0o600)
}

// Delete removes the token and the file at path. Missing credentials are not an
// error.
func (c *Credentials) Delete(path string) error {
	// Without a keyring there is no token there to remove.
	_, _ = withTimeout(func() (struct{}, error) {
		return struct{}{}, keyring.Delete(keyringService, c.Server)
	})
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// withTimeout runs a keyring call, giving up after keyringTimeout.
func withTimeout[T any](call func() (T, error)) (T, error) {
	type result struct {
		val T
		err error
	}
	ch := make(chan result, 1)
	go func() {
		val, err := call()
		ch <- result{val, err}
	}()
	select {
	case r := <-ch:
		return r.val, r.err
	case <-time.After(keyringTimeout):
		var zero T
		return zero, errors.New("timeout while waiting for the keyring")
	}
}
