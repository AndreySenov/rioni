// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package dns

import (
	"context"
	"log/slog"
	"time"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/logx"
	"github.com/AndreySenov/rioni/internal/relay"
	"github.com/miekg/dns"
	"golang.org/x/sync/errgroup"
)

type Server interface {
	Run(ctx context.Context) error
}

type server struct {
	logger       *slog.Logger
	relay        relay.Relay
	writeTimeout time.Duration
	udp          *dns.Server
	tcp          *dns.Server
}

const (
	componentName   = "dns-server"
	shutdownTimeout = 10 * time.Second
)

func NewServer(baseLogger *slog.Logger, config cfg.Dns, relay relay.Relay) Server {
	srv := &server{
		logger:       baseLogger.With(logx.ComponentKey, componentName),
		relay:        relay,
		writeTimeout: config.WriteTimeout(),
	}

	srv.udp = &dns.Server{
		Net:          "udp",
		Addr:         config.Address(),
		ReadTimeout:  config.ReadTimeout(),
		WriteTimeout: config.WriteTimeout(),
		Handler:      dns.HandlerFunc(srv.handle),
	}

	srv.tcp = &dns.Server{
		Net:          "tcp",
		Addr:         config.Address(),
		ReadTimeout:  config.ReadTimeout(),
		WriteTimeout: config.WriteTimeout(),
		Handler:      dns.HandlerFunc(srv.handle),
	}

	return srv
}

func (s *server) Run(ctx context.Context) error {
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error { return serve(gctx, s.udp) })
	g.Go(func() error { return serve(gctx, s.tcp) })
	return g.Wait()
}

func serve(ctx context.Context, srv *dns.Server) error {
	started := make(chan struct{})
	srv.NotifyStartedFunc = func() { close(started) }

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return err
	case <-started:
	}

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	if err := srv.ShutdownContext(shutdownCtx); err != nil {
		return err
	}

	return <-serveErr
}

func (s *server) handle(w dns.ResponseWriter, r *dns.Msg) {
	if s == nil {
		slog.Error("dns server is not initialized")
		handleFailed(w, r)
		return
	}

	if s.relay == nil {
		logx.ErrorForDnsRequest(s.logger, w, "DNS relay is not initialized")
		handleFailed(w, r)
		return
	}

	if r == nil {
		logx.ErrorForDnsRequest(s.logger, w, "DNS request is nil")
		handleFailed(w, r)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.writeTimeout)
	defer cancel()

	response, err := s.relay.Exchange(ctx, r)
	if err != nil {
		logx.ErrorForDnsRequest(s.logger, w, "failed to query upstream",
			"error", err,
		)
		handleFailed(w, r)
		return
	}

	if err = w.WriteMsg(response); err != nil {
		logx.ErrorForDnsRequest(s.logger, w, "failed to write DNS response",
			"error", err,
		)
		return
	}
}

func handleFailed(w dns.ResponseWriter, r *dns.Msg) {
	if w == nil || r == nil {
		return
	}
	m := new(dns.Msg)
	m.SetRcode(r, dns.RcodeServerFailure)
	_ = w.WriteMsg(m)
}
