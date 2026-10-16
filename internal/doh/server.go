// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package doh

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/httpx"
	"github.com/AndreySenov/rioni/internal/logx"
	"github.com/AndreySenov/rioni/internal/relay"
	"github.com/miekg/dns"
)

type Server interface {
	Run(ctx context.Context) error
}

type server struct {
	logger    *slog.Logger
	readLimit int64
	certFile  string
	keyFile   string
	relay     relay.Relay
	http      *http.Server
}

const (
	componentName   = "doh-server"
	uri             = "/dns-query"
	shutdownTimeout = 10 * time.Second
)

func NewServer(baseLogger *slog.Logger, config cfg.Http, relay relay.Relay) Server {
	srv := &server{
		logger:    baseLogger.With(logx.ComponentKey, componentName),
		readLimit: config.ReadLimit(),
		certFile:  config.Tls.CertFile(),
		keyFile:   config.Tls.KeyFile(),
		relay:     relay,
	}

	mux := http.NewServeMux()
	mux.HandleFunc(uri, srv.handle)

	srv.http = &http.Server{
		Addr:    config.Address(),
		Handler: mux,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
		},
		ReadHeaderTimeout: config.ReadHeaderTimeout(),
		ReadTimeout:       config.ReadTimeout(),
		WriteTimeout:      config.WriteTimeout(),
		IdleTimeout:       config.IdleTimeout(),
	}

	return srv
}

func (s *server) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.http.Addr)
	if err != nil {
		return err
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- s.http.ServeTLS(listener, s.certFile, s.keyFile)
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	if err := s.http.Shutdown(shutdownCtx); err != nil {
		return err
	}

	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (s *server) handle(w http.ResponseWriter, r *http.Request) {
	if s == nil {
		slog.Error("http server is not initialized")
		httpx.ErrorInternalServerError(w)
		return
	}

	if s.relay == nil {
		s.logger.Error("DNS relay is not initialized")
		httpx.ErrorInternalServerError(w)
		return
	}

	switch r.Method {
	case http.MethodPost:
		s.handlePost(w, r)
	case http.MethodGet:
		s.handleGet(w, r)
	default:
		logx.WarnForHttpRequest(s.logger, r, "unsupported method")
		w.Header().Set(httpx.HeaderAllow, http.MethodGet+", "+http.MethodPost)
		httpx.ErrorMethodNotAllowed(w)
	}
}

func (s *server) handlePost(w http.ResponseWriter, r *http.Request) {
	defer func() {
		_ = r.Body.Close()
	}()

	if accept := r.Header.Get(httpx.HeaderAccept); accept != httpx.ContentTypeApplicationDnsMessage {
		logx.WarnForHttpRequest(s.logger, r, "unsupported accept header",
			"accept", accept,
		)
		httpx.ErrorNotAcceptable(w)
		return
	}

	if contentType := r.Header.Get(httpx.HeaderContentType); contentType != httpx.ContentTypeApplicationDnsMessage {
		logx.WarnForHttpRequest(s.logger, r, "unsupported content type",
			"content_type", contentType,
		)
		httpx.ErrorUnsupportedMediaType(w)
		return
	}

	contentLength := r.ContentLength

	if contentLength == 0 {
		logx.WarnForHttpRequest(s.logger, r, "request body is empty")
		httpx.ErrorLengthRequired(w)
		return
	}

	if contentLength > s.readLimit {
		logx.WarnForHttpRequest(s.logger, r, "request body is too large",
			"content_length", contentLength,
			"read_limit", s.readLimit,
		)
		httpx.ErrorRequestEntityTooLarge(w)
		return
	}

	if contentLength == -1 {
		contentLength = s.readLimit
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, contentLength+1))
	if err != nil {
		logx.WarnForHttpRequest(s.logger, r, "failed to read request body",
			"error", err,
		)
		httpx.ErrorBadRequest(w)
		return
	}

	if int64(len(body)) > contentLength {
		logx.WarnForHttpRequest(s.logger, r, "request body is too large",
			"content_length", contentLength,
			"read_limit", s.readLimit,
		)
		httpx.ErrorRequestEntityTooLarge(w)
		return
	}

	s.exchange(body, w, r)
}

func (s *server) handleGet(w http.ResponseWriter, r *http.Request) {
	dnsParam := r.URL.Query().Get("dns")
	if dnsParam == "" {
		logx.WarnForHttpRequest(s.logger, r, "missing dns query parameter")
		httpx.ErrorBadRequest(w)
		return
	}

	dnsMessage, err := base64.RawURLEncoding.DecodeString(dnsParam)
	if err != nil {
		logx.WarnForHttpRequest(s.logger, r, "failed to decode DNS message",
			"error", err,
		)
		httpx.ErrorBadRequest(w)
		return
	}

	s.exchange(dnsMessage, w, r)
}

func (s *server) exchange(dnsMessage []byte, w http.ResponseWriter, r *http.Request) {
	query := new(dns.Msg)
	unpackErr := query.Unpack(dnsMessage)
	if unpackErr != nil {
		logx.WarnForHttpRequest(s.logger, r, "failed to decode DNS message",
			"error", unpackErr,
		)
		httpx.ErrorBadRequest(w)
		return
	}

	resp, err := s.relay.Exchange(r.Context(), query)
	if err != nil {
		logx.ErrorForHttpRequest(s.logger, r, "failed to relay DNS message",
			"error", err,
		)
		httpx.ErrorBadGateway(w)
		return
	}

	bytes, err := resp.Pack()
	if err != nil {
		logx.ErrorForHttpRequest(s.logger, r, "failed to pack DNS response",
			"error", err,
		)
		httpx.ErrorInternalServerError(w)
		return
	}

	w.Header().Set(httpx.HeaderContentType, httpx.ContentTypeApplicationDnsMessage)
	w.WriteHeader(http.StatusOK)

	_, err = w.Write(bytes)
	if err != nil {
		logx.ErrorForHttpRequest(s.logger, r, "failed to write response",
			"error", err,
		)
	}
}
