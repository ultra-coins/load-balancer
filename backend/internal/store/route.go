package store

import (
	"errors"

	"gorm.io/gorm"

	"github.com/appare45/load-balancer/internal/domain"
	"github.com/appare45/load-balancer/internal/route"
	"github.com/appare45/load-balancer/internal/target"
	"github.com/appare45/load-balancer/internal/user"
)

// RouteStore is a route.Repository on gorm. Get one from Store.Routes.
type RouteStore struct {
	db *gorm.DB
}

func (r *RouteStore) Create(userID user.ID, domainID domain.ID, groupID target.GroupID) (*route.Route, error) {
	rt := route.Route{UserID: userID, DomainID: domainID, TargetGroupID: groupID}
	err := r.db.Create(&rt).Error
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return nil, route.ErrDuplicate
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return nil, route.ErrNotFound
	case err != nil:
		return nil, err
	}
	return &rt, nil
}
