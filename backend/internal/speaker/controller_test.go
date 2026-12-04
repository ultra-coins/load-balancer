package speaker

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/appare45/load-balancer/internal/conf"
)

type fakeAnnouncer struct{ announced, withdrawn atomic.Int32 }

func (f *fakeAnnouncer) Announce() error { f.announced.Add(1); return nil }
func (f *fakeAnnouncer) Withdraw() error { f.withdrawn.Add(1); return nil }

func TestControllerHysteresis(t *testing.T) {
	ok, ng := true, false
	steps := []bool{ng, ok, ok, ok, ng, ng, ok, ng, ng, ng}
	// 3 successes advertise; the failure streak is reset by ok; 3 failures withdraw.
	wantAnnounced := []int{0, 0, 0, 1, 1, 1, 1, 1, 1, 1}
	wantWithdrawn := []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 1}

	var healthy bool
	a := &fakeAnnouncer{}
	c := NewController(func(context.Context) error {
		if healthy {
			return nil
		}
		return errors.New("down")
	}, a, conf.HealthConf{Interval: time.Second, Rise: 3, Fall: 3})

	for i, h := range steps {
		healthy = h
		c.Step(t.Context())
		if a.announced.Load() != int32(wantAnnounced[i]) || a.withdrawn.Load() != int32(wantWithdrawn[i]) {
			t.Fatalf("step %d: announced=%d withdrawn=%d, want %d/%d", i, a.announced.Load(), a.withdrawn.Load(), wantAnnounced[i], wantWithdrawn[i])
		}
	}
}
