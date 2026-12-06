// Command lbctl operates the load balancer's admin API.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"golang.org/x/oauth2"

	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/gen/admin/v1/adminv1connect"
	"github.com/appare45/load-balancer/internal/lbctl"
)

const usage = `usage: lbctl <command>

commands:
  login    sign in with the device authorization grant
  logout   end the session and forget the stored credentials
  whoami   show the signed-in user`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "lbctl:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("%s", usage)
	}
	path, err := lbctl.DefaultPath()
	if err != nil {
		return err
	}
	switch args[0] {
	case "login":
		return login(ctx, path, args[1:])
	case "logout":
		return logout(ctx, path)
	case "whoami":
		return whoami(ctx, path)
	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
}

func login(ctx context.Context, path string, args []string) error {
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	server := fs.String("server", os.Getenv("LBCTL_SERVER"), "admin URL (env LBCTL_SERVER)")
	issuer := fs.String("issuer", os.Getenv("LBCTL_ISSUER"), "OIDC issuer URL (env LBCTL_ISSUER)")
	clientID := fs.String("client-id", os.Getenv("LBCTL_CLIENT_ID"), "OIDC client ID, the one admin uses (env LBCTL_CLIENT_ID)")
	insecure := fs.Bool("insecure", false, "allow http for --server and --issuer (development only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *server == "" || *issuer == "" || *clientID == "" {
		return fmt.Errorf("--server, --issuer and --client-id are required")
	}
	if !*insecure {
		for _, u := range []string{*server, *issuer} {
			if err := lbctl.RequireHTTPS(u); err != nil {
				return err
			}
		}
	}

	creds, err := lbctl.Login(ctx, os.Stderr, *server, *issuer, *clientID)
	if err != nil {
		return err
	}
	if err := creds.Save(path); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Logged in.")
	return nil
}

func logout(ctx context.Context, path string) error {
	creds, err := lbctl.Load(path)
	if errors.Is(err, lbctl.ErrNotLoggedIn) {
		return nil
	}
	if err != nil {
		return err
	}
	revokeErr := creds.Revoke(ctx)
	return errors.Join(revokeErr, lbctl.Remove(path))
}

func whoami(ctx context.Context, path string) error {
	creds, err := lbctl.Load(path)
	if err != nil {
		return err
	}

	// An oauth2 client sends the token as Authorization: Bearer.
	httpClient := oauth2.NewClient(ctx, oauth2.StaticTokenSource(&oauth2.Token{AccessToken: creds.Token}))
	users := adminv1connect.NewUserServiceClient(
		connect.NewClient(connecthttp.NewTransport(httpClient, creds.Server)))
	me, err := users.GetMe(ctx, &adminv1.GetMeRequest{})
	if err != nil {
		return err
	}
	fmt.Println(me.Email)
	return nil
}
