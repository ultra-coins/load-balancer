package store

import (
	"github.com/ultra-coins/load-balancer/servers/internal/domain"
	"github.com/ultra-coins/load-balancer/servers/internal/route"
	"github.com/ultra-coins/load-balancer/servers/internal/session"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

var (
	_ domain.Repository  = (*DomainStore)(nil)
	_ route.Repository   = (*RouteStore)(nil)
	_ route.SiteReader   = (*RouteStore)(nil)
	_ session.Repository = (*SessionStore)(nil)
	_ user.Repository    = (*UserStore)(nil)
)
