package xds

import (
	"context"
	"log/slog"

	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	discovery "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	"github.com/envoyproxy/go-control-plane/pkg/server/v3"
)

// newCallbacks returns callbacks that log the streams envoy opens and the
// requests in which it rejects a configuration.
func newCallbacks() server.Callbacks {
	return server.CallbackFuncs{
		StreamOpenFunc: func(_ context.Context, id int64, typeURL string) error {
			slog.Info("xds stream opened", "stream", id, "type", typeURL)
			return nil
		},
		StreamClosedFunc: func(id int64, _ *core.Node) {
			slog.Info("xds stream closed", "stream", id)
		},
		StreamRequestFunc: func(id int64, req *discovery.DiscoveryRequest) error {
			if req.GetErrorDetail() != nil {
				slog.Error("envoy rejected configuration",
					"stream", id,
					"node", req.GetNode().GetId(),
					"type", req.GetTypeUrl(),
					"version", req.GetVersionInfo(),
					"message", req.GetErrorDetail().GetMessage())
			}
			return nil
		},
	}
}
