package web

import (
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httplog/v3"
	"github.com/ultra-coins/load-balancer/gen/admin/v1/adminv1connect"
	"github.com/ultra-coins/load-balancer/servers/internal/auth"
	"github.com/ultra-coins/load-balancer/servers/internal/client"
	"github.com/ultra-coins/load-balancer/servers/internal/conf"
	"github.com/ultra-coins/load-balancer/servers/internal/domain"
	"github.com/ultra-coins/load-balancer/servers/internal/httpx"
	"github.com/ultra-coins/load-balancer/servers/internal/route"
	"github.com/ultra-coins/load-balancer/servers/internal/target"
)

func Run(c conf.Conf, a *auth.Handler, targets target.Repository, domains domain.Repository, routes route.Repository) error {
	r := chi.NewRouter()
	r.Use(client.Middleware(c.Proxy.TrustedProxies, c.Proxy.ClientIPHeader))
	r.Use(httplog.RequestLogger(slog.Default(), nil))
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World!"))
	})
	r.Get("/login", httpx.Handle(a.Login))
	r.Get("/callback", httpx.Handle(a.Callback))
	r.Post("/logout", httpx.Handle(a.Logout))

	loginServer := connect.NewServer(hideInternalErrors())
	adminv1connect.RegisterAPILoginServiceHandler(loginServer, apiLoginService{auth: a})
	connecthttp.Mount(r, loginServer)
	r.Group(func(r chi.Router) {
		r.Use(a.RequireSignIn)
		server := connect.NewServer(hideInternalErrors())
		adminv1connect.RegisterAPISessionServiceHandler(server, apiSessionService{auth: a})
		adminv1connect.RegisterUserServiceHandler(server, userService{auth: a})
		adminv1connect.RegisterTargetServiceHandler(server, targetService{targets: targets})
		adminv1connect.RegisterDomainServiceHandler(server, domainService{domains: domains})
		adminv1connect.RegisterRouteServiceHandler(server, routeService{routes: routes})
		connecthttp.Mount(r, server)
	})
	addr := fmt.Sprintf(":%d", c.Port)
	slog.Info("starting server", "addr", addr)
	return newServer(addr, r).ListenAndServe()
}

// newServer returns a server for handler that takes HTTP/1.1 and HTTP/2
// without TLS.
func newServer(addr string, handler http.Handler) *http.Server {
	var p http.Protocols
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)
	return &http.Server{Addr: addr, Handler: handler, Protocols: &p}
}
