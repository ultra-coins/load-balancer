// Package naming holds the rules for the names people give to things, such as
// a target group.
package naming

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// MaxLength is the longest name, in characters.
const MaxLength = 255

// ErrInvalid is returned for a name that is blank or longer than MaxLength.
var ErrInvalid = errors.New("invalid name")

// Normalize returns s without the whitespace around it, which is how a name is
// stored.
func Normalize(s string) string {
	return strings.TrimSpace(s)
}

// Validate returns ErrInvalid unless name is a normalized name that is not
// longer than MaxLength.
func Validate(name string) error {
	if name == "" || name != Normalize(name) || utf8.RuneCountInString(name) > MaxLength {
		return ErrInvalid
	}
	return nil
}
