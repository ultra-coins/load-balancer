package store

import "github.com/appare45/load-balancer/internal/session"

var _ session.Repository = (*SessionStore)(nil)
