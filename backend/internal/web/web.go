package web

import (
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"
	"github.com/appare45/load-balancer/gen/admin/v1/adminv1connect"
	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/client"
	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/domain"
	"github.com/appare45/load-balancer/internal/httpx"
	"github.com/appare45/load-balancer/internal/route"
	"github.com/appare45/load-balancer/internal/target"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httplog/v3"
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

	r.Group(func(r chi.Router) {
		r.Use(a.RequireSignIn)
		opts := connect.WithInterceptors(hideInternalErrors())
		path, h := adminv1connect.NewUserServiceHandler(userService{auth: a}, opts)
		r.Mount(path, h)
		path, h = adminv1connect.NewTargetServiceHandler(targetService{targets: targets}, opts)
		r.Mount(path, h)
		path, h = adminv1connect.NewDomainServiceHandler(domainService{domains: domains}, opts)
		r.Mount(path, h)
		path, h = adminv1connect.NewRouteServiceHandler(routeService{routes: routes}, opts)
		r.Mount(path, h)
	})
	addr := fmt.Sprintf(":%d", c.Port)
	slog.Info("starting server", "addr", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		return err
	}
	return nil
}
