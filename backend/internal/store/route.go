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
	rt := route.Route{DomainID: domainID, TargetGroupID: groupID}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if owned, err := owns(tx, &domain.Domain{}, string(domainID), userID); err != nil {
			return err
		} else if !owned {
			return route.ErrDomainNotFound
		}
		if owned, err := owns(tx, &target.Group{}, string(groupID), userID); err != nil {
			return err
		} else if !owned {
			return route.ErrGroupNotFound
		}
		return tx.Create(&rt).Error
	})
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return nil, route.ErrDuplicate
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return nil, route.ErrDomainNotFound
	case err != nil:
		return nil, err
	}
	return &rt, nil
}

// owns reports whether the row of model with that id belongs to the user.
func owns(tx *gorm.DB, model any, id string, userID user.ID) (bool, error) {
	var n int64
	err := tx.Model(model).Where("id = ? AND user_id = ?", id, userID).Count(&n).Error
	return n > 0, err
}
