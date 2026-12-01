package store

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/appare45/load-balancer/internal/user"
)

// UserStore is a user.Repository on gorm. Get one from Store.Users.
type UserStore struct {
	db *gorm.DB
}

func (r *UserStore) UpsertUser(issuer, subject, email string) (string, error) {
	u := user.User{Issuer: issuer, Subject: subject, Email: email}
	err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "issuer"}, {Name: "subject"}},
		DoUpdates: clause.AssignmentColumns([]string{"email"}),
	}).Create(&u).Error
	if err != nil {
		return "", err
	}
	return u.ID, nil
}

func (r *UserStore) FindUser(id string) (*user.User, error) {
	var u user.User
	err := r.db.First(&u, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, user.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
