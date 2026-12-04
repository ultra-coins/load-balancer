// Package speaker advertises a VIP over BGP while the envoy in the same Pod
// is healthy.
package speaker

import (
	"context"
	"log/slog"
	"time"

	"github.com/appare45/load-balancer/internal/conf"
)

// Announcer advertises and withdraws the VIP.
type Announcer interface {
	Announce() error
	Withdraw() error
}

// Controller advertises the VIP after Rise consecutive successful checks and
// withdraws it after Fall consecutive failures. It starts withdrawn.
type Controller struct {
	check    func(context.Context) error
	announce Announcer
	interval time.Duration
	rise     int
	fall     int

	up        bool
	successes int
	failures  int
}

func NewController(check func(context.Context) error, a Announcer, c conf.HealthConf) *Controller {
	return &Controller{check: check, announce: a, interval: c.Interval, rise: c.Rise, fall: c.Fall}
}

// Run checks every interval until ctx is done, then withdraws the VIP.
func (c *Controller) Run(ctx context.Context) {
	t := time.NewTicker(c.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			c.withdraw("shutting down")
			return
		case <-t.C:
			c.Step(ctx)
		}
	}
}

// Step runs one check and applies the result.
func (c *Controller) Step(ctx context.Context) {
	err := c.check(ctx)
	if ctx.Err() != nil {
		return
	}
	if err == nil {
		c.successes++
		c.failures = 0
		if !c.up && c.successes >= c.rise {
			c.advertise()
		}
		return
	}
	c.failures++
	c.successes = 0
	if c.up && c.failures >= c.fall {
		c.withdraw("health check failed: " + err.Error())
	}
}

func (c *Controller) advertise() {
	if err := c.announce.Announce(); err != nil {
		slog.Error("advertise failed", "err", err)
		return
	}
	c.up = true
	slog.Info("advertised VIP", "reason", "envoy healthy", "successes", c.successes)
}

func (c *Controller) withdraw(reason string) {
	if !c.up {
		return
	}
	if err := c.announce.Withdraw(); err != nil {
		slog.Error("withdraw failed", "err", err)
		return
	}
	c.up = false
	slog.Info("withdrew VIP", "reason", reason)
}
