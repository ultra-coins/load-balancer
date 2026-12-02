package store

import (
	"github.com/appare45/load-balancer/internal/domain"
	"github.com/appare45/load-balancer/internal/route"
	"github.com/appare45/load-balancer/internal/session"
	"github.com/appare45/load-balancer/internal/user"
)

var (
	_ domain.Repository  = (*DomainStore)(nil)
	_ route.Repository   = (*RouteStore)(nil)
	_ route.SiteReader   = (*RouteStore)(nil)
	_ session.Repository = (*SessionStore)(nil)
	_ user.Repository    = (*UserStore)(nil)
)
