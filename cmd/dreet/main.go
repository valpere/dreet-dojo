// Command dreet serves the trainer and validates decks.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"dreet-dojo/internal/api"
	"dreet-dojo/internal/deck"
	"dreet-dojo/internal/mock"
	"dreet-dojo/internal/runner"
	"dreet-dojo/internal/sandbox"
	"dreet-dojo/internal/session"
	"dreet-dojo/internal/srs"
	"dreet-dojo/internal/web"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:])
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string) int {
	if len(args) == 0 {
		report(os.Stderr, "usage: dreet serve|validate [flags]\n")
		return exitInfra
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	decksDir := fs.String("decks", "/app/decks", "decks directory")
	switch args[0] {
	case "validate":
		if err := fs.Parse(args[1:]); err != nil {
			return exitInfra
		}
		runners, err := runner.NewDefaultRegistry()
		if err != nil {
			report(os.Stderr, "%v\n", err)
			return exitInfra
		}
		return validate(ctx, *decksDir, runners, os.Stdout)
	case "serve":
		opts := serveOptions{}
		fs.StringVar(&opts.addr, "addr", "127.0.0.1:8787", "HTTP address")
		fs.StringVar(&opts.data, "data", "/data", "directory of dreet.db")
		fs.StringVar(&opts.work, "work", "/work", "sandbox root")
		fs.IntVar(&opts.newPerDay, "new-per-day", 3, "new cards per day")
		fs.BoolVar(&opts.mock, "mock", false, "use fake runner, srs and sandbox")
		if err := fs.Parse(args[1:]); err != nil {
			return exitInfra
		}
		opts.decks = *decksDir
		if err := serve(ctx, opts); err != nil {
			slog.Error("serve", "err", err)
			return exitInvalid
		}
		return exitOK
	}
	report(os.Stderr, "unknown command %q\n", args[0])
	return exitInfra
}

type serveOptions struct {
	addr, data, work, decks string
	newPerDay               int
	mock                    bool
}

// knownLangs drops cards of unregistered languages (rule 6 of docs/hld.md §2.3).
type knownLangs struct {
	deck.Loader
	runners runner.Registry
}

func (k knownLangs) LoadAll(root string) ([]deck.Card, error) {
	cards, err := k.Loader.LoadAll(root)
	out := cards[:0]
	for _, c := range cards {
		if _, ok := k.runners.Get(c.Lang); !ok {
			err = errors.Join(err, fmt.Errorf("%s: language %q is not supported", c.DirPath, c.Lang))
			continue
		}
		out = append(out, c)
	}
	return out, err
}

func wire(opts serveOptions) (sandbox.Manager, runner.Registry, srs.Store, error) {
	if opts.mock {
		box := mock.NewSandbox()
		return box, mock.NewRegistry(box), mock.NewStore(), nil
	}
	box, err := sandbox.New(opts.work)
	if err != nil {
		return nil, nil, nil, err
	}
	runners, err := runner.NewDefaultRegistry()
	if err != nil {
		return nil, nil, nil, err
	}
	store, err := srs.Open(filepath.Join(opts.data, "dreet.db"))
	return box, runners, store, err
}

// routes puts the API under /api/ and the embedded UI everywhere else.
func routes(svc session.Service, langs []string) (http.Handler, error) {
	ui, err := web.Handler()
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", api.New(svc, langs))
	mux.Handle("/", ui)
	return mux, nil
}

func serve(ctx context.Context, opts serveOptions) (err error) {
	box, runners, store, err := wire(opts)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, store.Close()) }()

	svc := session.New(session.Config{
		Decks: knownLangs{deck.NewLoader(), runners}, Sandbox: box, Runners: runners, Store: store,
		DecksDir: opts.decks, NewPerDay: opts.newPerDay,
	})
	if err := svc.Sync(ctx); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, svc.Close()) }()

	handler, err := routes(svc, runners.Langs())
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: opts.addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", opts.addr, "mock", opts.mock)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	// Longer than one check (15 s) so a running attempt is recorded.
	shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}
