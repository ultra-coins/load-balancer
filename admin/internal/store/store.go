// Package store keeps sessions in the database.
package store

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/appare45/load-balancer/internal/session"
)

// Repository is a session.Repository on gorm.
type Repository struct {
	db *gorm.DB
}

// New migrates the session tables and returns a repository on db.
func New(db *gorm.DB) (*Repository, error) {
	if err := db.AutoMigrate(&session.Session{}, &session.PendingAuth{}); err != nil {
		return nil, err
	}
	return &Repository{db: db}, nil
}

func (r *Repository) FindSession(id string, now time.Time) (*session.Session, error) {
	var s session.Session
	err := r.db.Where("id = ? AND expires_at > ?", id, now).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, session.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) CreateSession(s *session.Session) error {
	return r.db.Create(s).Error
}

func (r *Repository) ExtendSession(id string, expiresAt time.Time) error {
	return r.db.Model(&session.Session{}).Where("id = ?", id).Update("expires_at", expiresAt).Error
}

func (r *Repository) ReplaceSession(old string, next *session.Session) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(next).Error; err != nil {
			return err
		}
		return deleteSession(tx, old)
	})
}

func (r *Repository) DeleteSession(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return deleteSession(tx, id)
	})
}

func deleteSession(tx *gorm.DB, id string) error {
	if err := tx.Where("session_id = ?", id).Delete(&session.PendingAuth{}).Error; err != nil {
		return err
	}
	return tx.Delete(&session.Session{}, "id = ?", id).Error
}

func (r *Repository) CreatePending(p *session.PendingAuth) error {
	return r.db.Create(p).Error
}

func (r *Repository) TakePending(sessionID, state string, notBefore time.Time) (*session.PendingAuth, bool, error) {
	var p session.PendingAuth
	res := r.db.Clauses(clause.Returning{}).
		Where("state = ? AND session_id = ? AND created_at > ?", state, sessionID, notBefore).
		Delete(&p)
	if res.Error != nil {
		return nil, false, res.Error
	}
	return &p, res.RowsAffected == 1, nil
}

func (r *Repository) DeleteExpired(now, pendingBefore time.Time) error {
	if err := r.db.Where("expires_at <= ?", now).Delete(&session.Session{}).Error; err != nil {
		return err
	}
	return r.db.Where("created_at <= ?", pendingBefore).Delete(&session.PendingAuth{}).Error
}
