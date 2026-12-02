// Package target holds the backends a user balances load across: a target
// group is a user's named set of targets, and a target is one ip and port in
// it.
package target

import (
	"errors"
	"net/netip"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/appare45/load-balancer/internal/user"
)

var (
	// ErrDuplicateName is returned when the user already has a target group
	// with that name.
	ErrDuplicateName = errors.New("target group name already used")
	// ErrInvalidName is returned for a target group whose name is blank or
	// longer than MaxNameLength.
	ErrInvalidName = errors.New("invalid target group name")
	// ErrInvalidAddress is returned for a target whose ip is not an IPv4
	// address or whose port is outside 1-65535.
	ErrInvalidAddress = errors.New("invalid target address")
	// ErrDuplicateTarget is returned when a group would have the same ip and
	// port twice.
	ErrDuplicateTarget = errors.New("duplicate target address")
)

// MaxNameLength is the longest name of a Group, in characters.
const MaxNameLength = 255

// GroupID identifies a Group.
type GroupID string

// ID identifies a Target.
type ID string

// Group is a user's named set of targets.
type Group struct {
	ID     GroupID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID user.ID `gorm:"type:uuid;not null;uniqueIndex:idx_target_groups_user_name"`
	Name   string  `gorm:"not null;uniqueIndex:idx_target_groups_user_name"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Group) TableName() string { return "target_groups" }

// Target is one backend address in a Group.
type Target struct {
	ID            ID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TargetGroupID GroupID `gorm:"type:uuid;not null;uniqueIndex:idx_targets_group_address"`
	IP            string  `gorm:"type:inet;not null;uniqueIndex:idx_targets_group_address"`
	Port          int     `gorm:"type:integer;not null;uniqueIndex:idx_targets_group_address"`
}

func (Target) TableName() string { return "targets" }

// Validate returns ErrInvalidAddress unless the target has an IPv4 address and
// a port in 1-65535.
func (t Target) Validate() error {
	if addr, err := netip.ParseAddr(t.IP); err != nil || !addr.Is4() || t.Port < 1 || t.Port > 65535 {
		return ErrInvalidAddress
	}
	return nil
}

// Validate returns ErrInvalidName for a name that is blank or longer than
// MaxNameLength.
func (g Group) Validate() error {
	if strings.TrimSpace(g.Name) == "" || utf8.RuneCountInString(g.Name) > MaxNameLength {
		return ErrInvalidName
	}
	return nil
}

// ValidateGroup checks what CreateGroup needs: a valid name and valid targets
// that are all different. It returns the first error of Group.Validate,
// Target.Validate or ErrDuplicateTarget.
func ValidateGroup(name string, targets []Target) error {
	if err := (Group{Name: name}).Validate(); err != nil {
		return err
	}
	type address struct {
		ip   string
		port int
	}
	seen := make(map[address]bool, len(targets))
	for _, t := range targets {
		if err := t.Validate(); err != nil {
			return err
		}
		a := address{t.IP, t.Port}
		if seen[a] {
			return ErrDuplicateTarget
		}
		seen[a] = true
	}
	return nil
}

// Repository stores target groups and their targets.
type Repository interface {
	// CreateGroup stores a group of the user together with its targets, in one
	// step, and returns them as stored. The name and targets must have passed
	// ValidateGroup. It returns ErrDuplicateName if the user has a group with
	// that name, and user.ErrNotFound if the user does not exist.
	CreateGroup(userID user.ID, name string, targets []Target) (*Group, []Target, error)
}
