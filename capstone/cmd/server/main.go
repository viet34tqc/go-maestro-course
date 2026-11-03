package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"example.com/go-maestro/capstone"
)

func run() error {
	ao, cc := os.Getenv("AO_URL"), os.Getenv("CC_URL")
	if ao == "" || cc == "" {
		return errors.New("set AO_URL and CC_URL to your local upstream fixtures; see capstone/README.md")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = time.Second
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	p1, err := capstone.NewHTTPProvider(ao, client, "ao")
	if err != nil {
		return err
	}
	p2, err := capstone.NewHTTPProvider(cc, client, "cc")
	if err != nil {
		return err
	}
	svc, err := capstone.NewService(context.Background(), map[string]capstone.Tenant{"tenant-a": {ProviderID: "ao-account-a", Provider: p1}, "tenant-b": {ProviderID: "cc-account-b", Provider: p2}}, capstone.Config{TTL: time.Second, FetchTimeout: 2 * time.Second, MaxEntries: 256})
	if err != nil {
		return err
	}
	defer svc.Close()
	// Development fixture only: these strings are public sample data, NOT real credentials.
	identity := func(r *http.Request) (string, error) {
		switch r.Header.Get("Authorization") {
		case "Bearer demo-a":
			return "tenant-a", nil
		case "Bearer demo-b":
			return "tenant-b", nil
		}
		return "", errors.New("unknown development fixture")
	}
	port := os.Getenv("CAPSTONE_PORT")
	if port == "" {
		port = "8080"
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return errors.New("CAPSTONE_PORT must be 1..65535")
	}
	srv := &http.Server{Addr: "127.0.0.1:" + port, Handler: capstone.Handler(svc, identity), ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	slog.Info("development capstone listening", "addr", srv.Addr)
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		svc.BeginDrain()
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := srv.Shutdown(shutdown)
		if err != nil {
			_ = srv.Close()
		}
		<-done
		return err
	}
}

func main() {
	if err := run(); err != nil {
		slog.Error("server exited", "error", err)
		os.Exit(1)
	}
}
