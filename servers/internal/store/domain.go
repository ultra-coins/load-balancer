package store

import (
	"errors"

	"gorm.io/gorm"

	"github.com/ultra-coins/load-balancer/servers/internal/domain"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// DomainStore is a domain.Repository on gorm. Get one from Store.Domains.
type DomainStore struct {
	db *gorm.DB
}

func (r *DomainStore) Create(userID user.ID, name string) (*domain.Domain, error) {
	d := domain.Domain{UserID: userID, Name: name}
	err := r.db.Create(&d).Error
	switch {
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return nil, user.ErrNotFound
	case err != nil:
		return nil, err
	}
	return &d, nil
}
