package speaker

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/appare45/load-balancer/internal/conf"
)

const (
	envoyAdminReadyURL = "http://127.0.0.1:9901/ready"
	envoyListenAddr    = "127.0.0.1:10000"
)

// Checker reports whether the envoy in the same Pod can take traffic.
type Checker struct {
	adminURL   string
	listenAddr string
	timeout    time.Duration
	client     *http.Client
}

func NewChecker(c conf.HealthConf) *Checker {
	return &Checker{adminURL: envoyAdminReadyURL, listenAddr: envoyListenAddr, timeout: c.Timeout, client: &http.Client{Timeout: c.Timeout}}
}

// Check succeeds when the admin /ready returns 200 and the listener accepts a
// TCP connection.
func (c *Checker) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.adminURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("admin ready: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("admin ready: status %d", resp.StatusCode)
	}

	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", c.listenAddr)
	if err != nil {
		return fmt.Errorf("listener: %w", err)
	}
	return conn.Close()
}
