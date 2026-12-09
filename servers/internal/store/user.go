package store

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// UserStore is a user.Repository on gorm. Get one from Store.Users.
type UserStore struct {
	db *gorm.DB
}

func (r *UserStore) UpsertUser(issuer, subject, email string) (user.ID, error) {
	u := user.User{Issuer: issuer, Subject: subject, Email: email}
	res := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "issuer"}, {Name: "subject"}},
		DoUpdates: clause.AssignmentColumns([]string{"email"}),
		Where: clause.Where{Exprs: []clause.Expression{
			clause.Expr{SQL: `"users"."email" IS DISTINCT FROM excluded."email"`},
		}},
	}).Create(&u)
	if res.Error != nil {
		return "", res.Error
	}
	if res.RowsAffected == 1 {
		return u.ID, nil
	}
	// The user is stored with this email already.
	var stored user.User
	err := r.db.Select("id").Where("issuer = ? AND subject = ?", issuer, subject).Take(&stored).Error
	return stored.ID, err
}

func (r *UserStore) FindUser(id user.ID) (*user.User, error) {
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
