// Command atlas-loader prints the schema Atlas should migrate to, as SQL.
//
// atlas.hcl runs it as an external schema. It lists the same models as the
// application, plus the foreign keys.
package main

import (
	"fmt"
	"io"
	"os"

	"ariga.io/atlas-provider-gorm/gormschema"

	"github.com/ultra-coins/load-balancer/servers/internal/domain"
	"github.com/ultra-coins/load-balancer/servers/internal/route"
	"github.com/ultra-coins/load-balancer/servers/internal/session"
	"github.com/ultra-coins/load-balancer/servers/internal/target"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// Session is session.Session with its foreign key to users.
type Session struct {
	session.Session
	User *user.User `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Session) TableName() string { return "sessions" }

// PendingAuth is session.PendingAuth with its foreign key to sessions.
type PendingAuth struct {
	session.PendingAuth
	Session *session.Session `gorm:"foreignKey:SessionID;references:ID;constraint:OnDelete:CASCADE"`
}

func (PendingAuth) TableName() string { return "pending_auths" }

// Group is target.Group with its foreign key to users.
type Group struct {
	target.Group
	User *user.User `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Group) TableName() string { return "target_groups" }

// Domain is domain.Domain with its foreign key to users.
type Domain struct {
	domain.Domain
	User *user.User `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Domain) TableName() string { return "domains" }

// Target is target.Target with its foreign key to target groups.
type Target struct {
	target.Target
	Group *target.Group `gorm:"foreignKey:TargetGroupID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Target) TableName() string { return "targets" }

// Route is route.Route with its foreign keys to domains and target groups.
// They include the user, so that a route can only join what its user owns.
type Route struct {
	route.Route
	Domain *domain.Domain `gorm:"foreignKey:DomainID,UserID;references:ID,UserID;constraint:OnDelete:CASCADE"`
	Group  *target.Group  `gorm:"foreignKey:TargetGroupID,UserID;references:ID,UserID;constraint:OnDelete:CASCADE"`
}

func (Route) TableName() string { return "routes" }

func main() {
	stmts, err := gormschema.New("postgres").Load(&user.User{}, &Session{}, &PendingAuth{}, &Domain{}, &Group{}, &Target{}, &Route{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load gorm schema: %v\n", err)
		os.Exit(1)
	}
	io.WriteString(os.Stdout, stmts)
}
