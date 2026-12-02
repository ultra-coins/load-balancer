// Package route holds the routes of a user, each of which sends the traffic of
// a domain to a target group. Storage is behind Repository.
package route

import (
	"context"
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
	// ErrDuplicate is returned when the domain already has a route.
	ErrDuplicate = errors.New("domain already has a route")
)

// ID identifies a Route.
type ID string

// Route sends the traffic of a domain to a target group. A domain has at most
// one route.
type Route struct {
	ID ID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	// UserID is the owner of both the domain and the target group; the
	// foreign keys of DomainID and TargetGroupID include it. The unique index
	// includes it too, so that another user's route is never reported as a
	// duplicate before the foreign keys reject the pair.
	UserID        user.ID        `gorm:"type:uuid;not null;uniqueIndex:idx_routes_user_domain"`
	DomainID      domain.ID      `gorm:"type:uuid;not null;uniqueIndex:idx_routes_user_domain"`
	TargetGroupID target.GroupID `gorm:"type:uuid;not null;index:idx_routes_target_group"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Route) TableName() string { return "routes" }

// Destination is a target group with its targets, which a Site sends traffic to.
type Destination struct {
	Group   target.Group
	Targets []target.Target
}

// Site is a domain with the destination its route points to.
type Site struct {
	Domain      domain.Domain
	Destination Destination
}

// Repository stores routes.
type Repository interface {
	// Create stores a route from the domain to the target group, both of which
	// must belong to the user, and returns it as stored. It returns
	// ErrNotFound if the user does not own them, and ErrDuplicate if the
	// domain already has a route.
	Create(userID user.ID, domainID domain.ID, groupID target.GroupID) (*Route, error)
}

// SiteReader reads the routes as the sites they serve.
type SiteReader interface {
	// ListSites returns a site for every route, with the target group and
	// targets it points to.
	ListSites(ctx context.Context) ([]Site, error)
}
