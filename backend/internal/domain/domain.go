// Package domain holds the domain of a user, which is named after the user.
// Storage is behind Repository.
package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/appare45/load-balancer/internal/user"
)

// MaxNameLength is the longest name. With a hyphen and a UUID after it, the
// name still fits in a 63-character DNS label.
const MaxNameLength = 20

// ErrInvalidName is returned for a name that is not 1-MaxNameLength lowercase
// letters, digits and hyphens, that starts or ends with a hyphen, or that
// starts with "xn--", which marks an encoded label.
var ErrInvalidName = errors.New("invalid domain name")

// validName is dns1123LabelFmt of k8s.io/apimachinery/pkg/util/validation,
// copied from there: an RFC 1123 label.
var validName = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

// ID identifies a Domain.
type ID string

// Domain is the domain of a user.
type Domain struct {
	ID     ID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid();uniqueIndex:idx_domains_id_user"`
	UserID user.ID `gorm:"type:uuid;not null;index:idx_domains_user;uniqueIndex:idx_domains_id_user"`
	Name   string  `gorm:"not null"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Host returns the host name the domain is served on under hostSuffix.
func (d Domain) Host(hostSuffix string) string {
	return fmt.Sprintf("%s-%s.%s", d.Name, d.ID, hostSuffix)
}

// ValidateName returns ErrInvalidName unless name can be part of a host name.
func ValidateName(name string) error {
	if len(name) > MaxNameLength || !validName.MatchString(name) || strings.HasPrefix(name, "xn--") {
		return ErrInvalidName
	}
	return nil
}

// Repository stores domains.
type Repository interface {
	// Create stores a domain of the user and returns it as stored. The name
	// must have passed ValidateName. It returns user.ErrNotFound if the user
	// does not exist.
	Create(userID user.ID, name string) (*Domain, error)
}
