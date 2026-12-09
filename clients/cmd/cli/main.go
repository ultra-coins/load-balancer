// Command lbctl operates the load balancer's admin API.
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"connectrpc.com/connect/v2"

	"github.com/ultra-coins/load-balancer/clients/internal/apiclient"
	"github.com/ultra-coins/load-balancer/clients/internal/cli"
	adminv1 "github.com/ultra-coins/load-balancer/gen/admin/v1"
	"github.com/ultra-coins/load-balancer/gen/admin/v1/adminv1connect"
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
	path, err := cli.DefaultPath()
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

// What login connects to when neither a flag nor its environment variable says
// otherwise.
const (
	defaultServer   = "https://lb-stg-admin.dev3.appare45.com"
	defaultIssuer   = "https://dex.dev3.appare45.com"
	defaultClientID = "lb-stg"
)

func login(ctx context.Context, path string, args []string) error {
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	server := fs.String("server", cmp.Or(os.Getenv("LBCTL_SERVER"), defaultServer), "admin URL (env LBCTL_SERVER)")
	issuer := fs.String("issuer", cmp.Or(os.Getenv("LBCTL_ISSUER"), defaultIssuer), "OIDC issuer URL (env LBCTL_ISSUER)")
	clientID := fs.String("client-id", cmp.Or(os.Getenv("LBCTL_CLIENT_ID"), defaultClientID), "OIDC client ID, the one admin uses (env LBCTL_CLIENT_ID)")
	insecure := fs.Bool("insecure", false, "allow http for --server and --issuer (development only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !*insecure {
		for _, u := range []string{*server, *issuer} {
			if err := apiclient.RequireHTTPS(u); err != nil {
				return fmt.Errorf("%w; pass --insecure to allow http", err)
			}
		}
	}

	if _, err := cli.Load(path); err == nil {
		return errors.New("already logged in; run `lbctl logout` first")
	}

	idToken, err := cli.Login(ctx, os.Stderr, *issuer, *clientID)
	if err != nil {
		return err
	}
	token, err := apiclient.CreateSession(ctx, *server, idToken)
	if err != nil {
		return err
	}
	creds := &cli.Credentials{Server: *server, Token: token}
	inFile, err := creds.Save(path)
	if err != nil {
		return err
	}
	if inFile {
		fmt.Fprintf(os.Stderr, "No keyring is available; the token is stored in %s.\n", path)
	}
	fmt.Fprintln(os.Stderr, "Logged in.")
	return nil
}

func logout(ctx context.Context, path string) error {
	creds, err := cli.Load(path)
	if errors.Is(err, cli.ErrNotLoggedIn) {
		return nil
	}
	if err != nil {
		return err
	}
	revokeErr := apiclient.DeleteSession(ctx, creds.Server, creds.Token)
	return errors.Join(revokeErr, creds.Delete(path))
}

func whoami(ctx context.Context, path string) error {
	creds, err := cli.Load(path)
	if err != nil {
		return err
	}

	users := adminv1connect.NewUserServiceClient(
		connect.NewClient(apiclient.NewTransport(creds.Server, creds.Token)))
	me, err := users.GetMe(ctx, &adminv1.GetMeRequest{})
	if err != nil {
		return err
	}
	fmt.Println(me.Email)
	return nil
}
