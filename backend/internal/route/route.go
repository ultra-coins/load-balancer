// Package route holds the routes of a user, each of which sends the traffic of
// a domain to a target group. Storage is behind Repository.
package route

import (
	"errors"
	"time"

	"github.com/appare45/load-balancer/internal/domain"
	"github.com/appare45/load-balancer/internal/target"
	"github.com/appare45/load-balancer/internal/user"
)

var (
	// ErrDomainNotFound is returned when the user has no domain with that id,
	// or when the domain or the target group is deleted while the route is
	// being stored.
	ErrDomainNotFound = errors.New("domain not found")
	// ErrGroupNotFound is returned when the user has no target group with that id.
	ErrGroupNotFound = errors.New("target group not found")
	// ErrDuplicate is returned when the domain already has a route to the
	// target group.
	ErrDuplicate = errors.New("route already exists")
)

// ID identifies a Route.
type ID string

// Route sends the traffic of a domain to a target group.
type Route struct {
	ID            ID             `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DomainID      domain.ID      `gorm:"type:uuid;not null;uniqueIndex:idx_routes_domain_group"`
	TargetGroupID target.GroupID `gorm:"type:uuid;not null;uniqueIndex:idx_routes_domain_group;index:idx_routes_target_group"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Route) TableName() string { return "routes" }

// Repository stores routes.
type Repository interface {
	// Create stores a route from the domain to the target group, both of which
	// must belong to the user, and returns it as stored. It returns
	// ErrDomainNotFound or ErrGroupNotFound if the user does not own them, and
	// ErrDuplicate if the route exists.
	Create(userID user.ID, domainID domain.ID, groupID target.GroupID) (*Route, error)
}
