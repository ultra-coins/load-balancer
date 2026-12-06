package conf

import (
	"fmt"
	"net/netip"
	"net/url"
	"time"

	"github.com/caarlos0/env/v11"
)

type Conf struct {
	Port int `env:"PORT" envDefault:"4000"`
	// PublicURL is where browsers reach this app, such as
	// https://admin.example.com. Cookie security and the OIDC redirect URL
	// derive from it.
	PublicURL url.URL `env:"PUBLIC_URL,required"`
	DB        DBConf
	OIDC      OIDCConf
	Session   SessionConf
	Proxy     ProxyConf
}

type SessionConf struct {
	// TTL is how long an idle browser session is kept.
	TTL time.Duration `env:"SESSION_TTL" envDefault:"12h"`
	// CLITTL is how long an idle CLI session is kept.
	CLITTL time.Duration `env:"SESSION_CLI_TTL" envDefault:"720h"`
	// PendingTTL is how long a started authorization may take to come back.
	PendingTTL time.Duration `env:"SESSION_PENDING_TTL" envDefault:"10m"`
}

// ProxyConf configures how the client address is found behind reverse proxies.
// With no TrustedProxies it is the address of the connection.
type ProxyConf struct {
	// TrustedProxies are the address ranges of the proxies in front of the app,
	// such as 10.0.0.0/8, comma-separated without spaces. The header is read
	// only on connections from them.
	TrustedProxies []netip.Prefix `env:"TRUSTED_PROXIES" envSeparator:","`
	// ClientIPHeader is the header the proxies put the client address in:
	// X-Forwarded-For is read as a chain, any other header as a single address.
	ClientIPHeader string `env:"CLIENT_IP_HEADER" envDefault:"X-Forwarded-For"`
}

type DBConf struct {
	DSN string `env:"DB_DSN,required"`
}

type OIDCConf struct {
	Issuer string `env:"OIDC_ISSUER,required"`
	// ClientID is the public client shared by the browser login and the CLI.
	ClientID string `env:"OIDC_CLIENT_ID,required"`
}

// Secure reports whether PublicURL is https.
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
