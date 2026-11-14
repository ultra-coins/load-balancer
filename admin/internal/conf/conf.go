package conf

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type Conf struct {
	Port    int `env:"PORT" envDefault:"4000"`
	DB      DBConf
	OIDC    OIDCConf
	Session SessionConf
}

type SessionConf struct {
	// TTL is how long an idle session is kept.
	TTL time.Duration `env:"SESSION_TTL" envDefault:"12h"`
	// PendingTTL is how long a started authorization may take to come back.
	PendingTTL time.Duration `env:"SESSION_PENDING_TTL" envDefault:"10m"`
}

type DBConf struct {
	DSN string `env:"DB_DSN,required"`
}

type OIDCConf struct {
	Issuer       string `env:"OIDC_ISSUER,required"`
	ClientID     string `env:"OIDC_CLIENT_ID,required"`
	ClientSecret string `env:"OIDC_CLIENT_SECRET,required"`
	RedirectURL  string `env:"OIDC_REDIRECT_URL,required"`
}

func NewConf() (*Conf, error) {
	var c Conf
	if err := env.Parse(&c); err != nil {
		return nil, err
	}
	return &c, nil
}
