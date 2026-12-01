package store

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/appare45/load-balancer/internal/user"
)

// UserStore is a user.Repository on gorm. Get one from Store.Users.
type UserStore struct {
	db *gorm.DB
}

func (r *UserStore) UpsertUser(issuer, subject, email string) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "issuer"}, {Name: "subject"}},
		DoUpdates: clause.AssignmentColumns([]string{"email"}),
	}).Create(&user.User{Issuer: issuer, Subject: subject, Email: email}).Error
}
