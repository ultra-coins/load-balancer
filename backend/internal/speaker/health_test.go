package speaker

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/appare45/load-balancer/internal/conf"
)

func TestCheck(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	status := http.StatusOK
	admin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
	defer admin.Close()

	chk := NewChecker(conf.HealthConf{Timeout: time.Second})
	chk.adminURL, chk.listenAddr = admin.URL, ln.Addr().String()

	if err := chk.Check(t.Context()); err != nil {
		t.Fatalf("healthy: %v", err)
	}
	status = http.StatusServiceUnavailable
	if chk.Check(t.Context()) == nil {
		t.Fatal("admin not ready should fail")
	}
	status = http.StatusOK
	ln.Close()
	if chk.Check(t.Context()) == nil {
		t.Fatal("closed listener should fail")
	}
}
