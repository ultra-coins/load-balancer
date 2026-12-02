package store

import (
	"errors"

	"gorm.io/gorm"

	"github.com/appare45/load-balancer/internal/target"
	"github.com/appare45/load-balancer/internal/user"
)

// TargetStore is a target.Repository on gorm. Get one from Store.Targets.
type TargetStore struct {
	db *gorm.DB
}

func (r *TargetStore) CreateGroup(userID user.ID, name string, targets []target.Target) (*target.Group, []target.Target, error) {
	g := target.Group{UserID: userID, Name: name}
	if err := g.Validate(); err != nil {
		return nil, nil, err
	}
	for _, t := range targets {
		if err := t.Validate(); err != nil {
			return nil, nil, err
		}
	}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&g).Error; err != nil {
			return err
		}
		if len(targets) == 0 {
			return nil
		}
		for i := range targets {
			targets[i].TargetGroupID = g.ID
		}
		return tx.Create(&targets).Error
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, nil, target.ErrDuplicateName
	}
	if err != nil {
		return nil, nil, err
	}
	return &g, targets, nil
}
