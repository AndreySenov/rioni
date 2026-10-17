// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package server

import (
	"context"
	"log/slog"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/logx"
	"github.com/AndreySenov/rioni/internal/relay"
	"github.com/miekg/dns"
	"golang.org/x/sync/errgroup"
)

type DNSServer struct {
	logger *slog.Logger
	relay  *relay.Relay
	udp    *dns.Server
	tcp    *dns.Server
}

const (
	dnsComponentName = "dns-server"
)

func NewDNSServer(baseLogger *slog.Logger, config cfg.Dns, relay *relay.Relay) *DNSServer {
	srv := &DNSServer{
		logger: baseLogger.With(logx.ComponentKey, dnsComponentName),
		relay:  relay,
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

func (s *DNSServer) Run(ctx context.Context) error {
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error { return serveDNS(gctx, s.udp) })
	g.Go(func() error { return serveDNS(gctx, s.tcp) })
	return g.Wait()
}

func serveDNS(ctx context.Context, srv *dns.Server) error {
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

func (s *DNSServer) handle(w dns.ResponseWriter, r *dns.Msg) {
	response, err := s.relay.Exchange(context.Background(), r)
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
	m := new(dns.Msg)
	m.SetRcode(r, dns.RcodeServerFailure)
	_ = w.WriteMsg(m)
}
