// Command atlas-loader prints the schema Atlas should migrate to, as SQL.
//
// atlas.hcl runs it as an external schema. It lists the same models as the
// application, plus the foreign keys, which the models leave out on purpose:
// putting User on Session would make session depend on user, and saving a
// Session with its User set would also write the users table.
package main

import (
	"fmt"
	"io"
	"os"

	"ariga.io/atlas-provider-gorm/gormschema"

	"github.com/appare45/load-balancer/internal/session"
	"github.com/appare45/load-balancer/internal/user"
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

func main() {
	stmts, err := gormschema.New("postgres").Load(&user.User{}, &Session{}, &PendingAuth{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load gorm schema: %v\n", err)
		os.Exit(1)
	}
	io.WriteString(os.Stdout, stmts)
}
