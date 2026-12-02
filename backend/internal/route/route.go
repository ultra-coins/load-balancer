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
	// ErrNotFound is returned when the user has no domain or no target group
	// with that id, or when one is deleted while the route is being stored.
	ErrNotFound = errors.New("domain or target group not found")
	// ErrDuplicate is returned when the domain already has a route to the
	// target group.
	ErrDuplicate = errors.New("route already exists")
)

// ID identifies a Route.
type ID string

// Route sends the traffic of a domain to a target group.
type Route struct {
	ID ID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	// UserID is the owner of both the domain and the target group; the
	// foreign keys of DomainID and TargetGroupID include it. The unique index
	// includes it too, so that another user's route is never reported as a
	// duplicate before the foreign keys reject the pair.
	UserID        user.ID        `gorm:"type:uuid;not null;uniqueIndex:idx_routes_user_domain_group"`
	DomainID      domain.ID      `gorm:"type:uuid;not null;uniqueIndex:idx_routes_user_domain_group"`
	TargetGroupID target.GroupID `gorm:"type:uuid;not null;uniqueIndex:idx_routes_user_domain_group;index:idx_routes_target_group"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Route) TableName() string { return "routes" }

// Destination is a target group with its targets, which a Site sends traffic to.
type Destination struct {
	Group   target.Group
	Targets []target.Target
}

// Site is a domain with the destinations of its routes.
type Site struct {
	Domain       domain.Domain
	Destinations []Destination
}

// Repository stores routes.
type Repository interface {
	// Create stores a route from the domain to the target group, both of which
	// must belong to the user, and returns it as stored. It returns
	// ErrNotFound if the user does not own them, and ErrDuplicate if the route
	// exists.
	Create(userID user.ID, domainID domain.ID, groupID target.GroupID) (*Route, error)
}

// SiteReader reads the routes as the sites they serve.
type SiteReader interface {
	// ListSites returns every domain that has a route, with the target groups
	// and targets its routes point to.
	ListSites() ([]Site, error)
}
