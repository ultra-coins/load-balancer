package conf

import (
	"fmt"
	"net/url"
	"time"

	"github.com/caarlos0/env/v11"
)

type Conf struct {
	Port int `env:"PORT" envDefault:"4000"`
	// PublicURL is where browsers reach this app, such as
	// https://admin.example.com. It is the one place that says so: whether
	// cookies must be Secure and where the provider sends the browser back to
	// both follow from it. It is the address outside any proxy that ends TLS, not
	// the one the app listens on.
	PublicURL url.URL `env:"PUBLIC_URL,required"`
	DB        DBConf
	OIDC      OIDCConf
	Session   SessionConf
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
}

// Secure reports whether browsers reach the app over https, so that its cookies
// must be Secure.
func (c Conf) Secure() bool { return c.PublicURL.Scheme == "https" }

// RedirectURL is where the provider sends the browser back to after sign-in.
func (c Conf) RedirectURL() string { return c.PublicURL.JoinPath("/callback").String() }

func NewConf() (*Conf, error) {
	var c Conf
	if err := env.Parse(&c); err != nil {
		return nil, err
	}
	if s := c.PublicURL.Scheme; (s != "http" && s != "https") || c.PublicURL.Host == "" {
		return nil, fmt.Errorf("PUBLIC_URL must be an http or https URL with a host, got %q", c.PublicURL.String())
	}
	return &c, nil
}
