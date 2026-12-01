package store

import (
	"github.com/appare45/load-balancer/internal/session"
	"github.com/appare45/load-balancer/internal/user"
)

var (
	_ session.Repository = (*SessionStore)(nil)
	_ user.Repository    = (*UserStore)(nil)
)
