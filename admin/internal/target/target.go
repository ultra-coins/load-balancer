// Package target holds the backends a user balances load across: a target
// group is a user's named set of targets, and a target is one ip and port in
// it.
package target

import (
	"errors"
	"net/netip"
	"time"

	"github.com/appare45/load-balancer/internal/user"
)

var (
	// ErrDuplicateName is returned when the user already has a target group
	// with that name.
	ErrDuplicateName = errors.New("target group name already used")
	// ErrInvalidName is returned for a target group without a name.
	ErrInvalidName = errors.New("invalid target group name")
	// ErrInvalidAddress is returned for a target whose ip is not an IP address
	// or whose port is outside 1-65535.
	ErrInvalidAddress = errors.New("invalid target address")
)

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
	TargetGroupID GroupID `gorm:"type:uuid;not null;index"`
	IP            string  `gorm:"type:inet;not null"`
	Port          int     `gorm:"not null"`
}

func (Target) TableName() string { return "targets" }

// Validate returns ErrInvalidAddress unless the target has an IP address and a
// port in 1-65535.
func (t Target) Validate() error {
	if _, err := netip.ParseAddr(t.IP); err != nil || t.Port < 1 || t.Port > 65535 {
		return ErrInvalidAddress
	}
	return nil
}

// Validate returns ErrInvalidName for a group without a name.
func (g Group) Validate() error {
	if g.Name == "" {
		return ErrInvalidName
	}
	return nil
}

// Repository stores target groups and their targets.
type Repository interface {
	// CreateGroup stores a group of the user together with its targets, in one
	// step. It returns ErrInvalidName or ErrInvalidAddress for a name or target
	// that Validate rejects, and ErrDuplicateName if the user has a group with
	// that name.
	CreateGroup(userID user.ID, name string, targets []Target) (*Group, []Target, error)
}
