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
	// ErrInvalidAddress is returned for a target whose ip is not an IP address
	// or whose port is outside 1-65535.
	ErrInvalidAddress = errors.New("invalid target address")
)

// GroupID identifies a Group.
type GroupID string

// TargetID identifies a Target.
type TargetID string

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
	ID            TargetID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TargetGroupID GroupID  `gorm:"type:uuid;not null;index"`
	IP            string   `gorm:"type:inet;not null"`
	Port          int      `gorm:"not null"`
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
