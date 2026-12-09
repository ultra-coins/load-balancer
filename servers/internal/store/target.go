package store

import (
	"errors"
	"slices"

	"gorm.io/gorm"

	"github.com/ultra-coins/load-balancer/servers/internal/target"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// TargetStore is a target.Repository on gorm. Get one from Store.Targets.
type TargetStore struct {
	db *gorm.DB
}

func (r *TargetStore) CreateGroup(userID user.ID, name string, targets []target.Target) (*target.Group, []target.Target, error) {
	g := target.Group{UserID: userID, Name: name}
	created := slices.Clone(targets)
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&g).Error; err != nil {
			return groupErr(err)
		}
		if len(created) == 0 {
			return nil
		}
		for i := range created {
			created[i].TargetGroupID = g.ID
		}
		return tx.Create(&created).Error
	})
	if err != nil {
		return nil, nil, err
	}
	return &g, created, nil
}

// groupErr translates what storing a group can fail with.
func groupErr(err error) error {
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return target.ErrDuplicateName
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return user.ErrNotFound
	}
	return err
}
