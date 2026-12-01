package store

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/appare45/load-balancer/internal/session"
)

// foreignKeyViolation is the SQLSTATE of a foreign key violation.
const foreignKeyViolation = "23503"

// SessionStore is a session.Repository on gorm. Get one from Store.Sessions.
type SessionStore struct {
	db *gorm.DB
}

func (r *SessionStore) FindSession(id string, now time.Time) (*session.Session, error) {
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

func (r *SessionStore) CreateSession(s *session.Session) error {
	return r.db.Create(s).Error
}

func (r *SessionStore) TouchSession(id string, expiresAt time.Time, c session.Client) error {
	return r.db.Model(&session.Session{}).Where("id = ?", id).Updates(map[string]any{
		"expires_at":        expiresAt,
		"client_ip":         c.IP,
		"client_user_agent": c.UserAgent,
	}).Error
}

func (r *SessionStore) ReplaceSession(old string, next *session.Session) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(next).Error; err != nil {
			return err
		}
		return deleteSession(tx, old)
	})
}

func (r *SessionStore) DeleteSession(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return deleteSession(tx, id)
	})
}

func deleteSession(tx *gorm.DB, id string) error {
	return tx.Delete(&session.Session{}, "id = ?", id).Error
}

func (r *SessionStore) CreatePending(p *session.PendingAuth) error {
	err := r.db.Create(p).Error
	if e, ok := errors.AsType[*pgconn.PgError](err); ok && e.Code == foreignKeyViolation {
		return session.ErrNotFound
	}
	return err
}

func (r *SessionStore) TakePending(sessionID, state string, notBefore time.Time) (*session.PendingAuth, bool, error) {
	var p session.PendingAuth
	res := r.db.Clauses(clause.Returning{}).
		Where("state = ? AND session_id = ? AND created_at > ?", state, sessionID, notBefore).
		Delete(&p)
	if res.Error != nil {
		return nil, false, res.Error
	}
	return &p, res.RowsAffected == 1, nil
}

func (r *SessionStore) DeleteExpired(now, pendingBefore time.Time) error {
	if err := r.db.Where("expires_at <= ?", now).Delete(&session.Session{}).Error; err != nil {
		return err
	}
	return r.db.Where("created_at <= ?", pendingBefore).Delete(&session.PendingAuth{}).Error
}
