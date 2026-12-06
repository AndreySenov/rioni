// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package server

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/httpx"
	"github.com/AndreySenov/rioni/internal/logx"
	"github.com/AndreySenov/rioni/internal/relay"
	"github.com/miekg/dns"
)

type DOHServer struct {
	logger    *slog.Logger
	readLimit int64
	certFile  string
	keyFile   string
	relay     *relay.Relay
	mux       *http.ServeMux
	http      *http.Server
}

const (
	dohComponentName = "doh-server"
	dohURI           = "/dns-query"
)

func NewDOHServer(baseLogger *slog.Logger, config cfg.HTTP, relay *relay.Relay) *DOHServer {
	srv := &DOHServer{
		logger:    baseLogger.With(logx.ComponentKey, dohComponentName),
		readLimit: int64(config.ReadLimit),
		certFile:  config.TLS.CertFile,
		keyFile:   config.TLS.KeyFile,
		relay:     relay,
		mux:       http.NewServeMux(),
	}

	srv.mux.HandleFunc(http.MethodGet+" "+dohURI, srv.handleGet)
	srv.mux.HandleFunc(http.MethodPost+" "+dohURI, srv.handlePost)

	srv.http = &http.Server{
		Addr:    config.Address,
		Handler: srv,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
		},
		ReadHeaderTimeout: config.ReadHeaderTimeout,
		ReadTimeout:       config.ReadTimeout,
		WriteTimeout:      config.WriteTimeout,
		IdleTimeout:       config.IdleTimeout,
	}

	return srv
}

func (s *DOHServer) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.http.Addr)
	if err != nil {
		return err
	}
	defer func() {
		_ = listener.Close()
	}()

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

func (s *DOHServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *DOHServer) handlePost(w http.ResponseWriter, r *http.Request) {
	if !s.checkAccept(w, r) {
		return
	}

	if contentType, _, err := httpx.GetRequestContentType(r); err != nil || contentType != httpx.ContentTypeApplicationDNSMessage {
		logx.WarnForHTTPRequest(s.logger, r, "unsupported content type",
			"content_type", r.Header.Get(httpx.HeaderContentType),
		)
		httpx.ErrorUnsupportedMediaType(w)
		return
	}

	contentLength := r.ContentLength

	if contentLength == 0 {
		logx.WarnForHTTPRequest(s.logger, r, "request body is empty")
		httpx.ErrorBadRequest(w)
		return
	}

	if contentLength > s.readLimit {
		logx.WarnForHTTPRequest(s.logger, r, "request body is too large",
			"content_length", contentLength,
			"read_limit", s.readLimit,
		)
		httpx.ErrorRequestEntityTooLarge(w)
		return
	}

	//noinspection GoResourceLeak
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, s.readLimit))
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			logx.WarnForHTTPRequest(s.logger, r, "request body is too large",
				"content_length", contentLength,
				"read_limit", s.readLimit,
			)
			httpx.ErrorRequestEntityTooLarge(w)
			return
		}

		logx.WarnForHTTPRequest(s.logger, r, "failed to read request body",
			"error", err,
		)
		httpx.ErrorBadRequest(w)
		return
	}

	s.exchange(body, w, r)
}

func (s *DOHServer) handleGet(w http.ResponseWriter, r *http.Request) {
	if !s.checkAccept(w, r) {
		return
	}

	dnsParam := r.URL.Query().Get("dns")
	if dnsParam == "" {
		logx.WarnForHTTPRequest(s.logger, r, "missing dns query parameter")
		httpx.ErrorBadRequest(w)
		return
	}

	dnsMessage, err := base64.RawURLEncoding.DecodeString(dnsParam)
	if err != nil {
		logx.WarnForHTTPRequest(s.logger, r, "failed to decode DNS message",
			"error", err,
		)
		httpx.ErrorBadRequest(w)
		return
	}

	s.exchange(dnsMessage, w, r)
}

func (s *DOHServer) checkAccept(w http.ResponseWriter, r *http.Request) bool {
	if httpx.AcceptsMediaType(r, httpx.ContentTypeApplicationDNSMessage) {
		return true
	}

	logx.WarnForHTTPRequest(s.logger, r, "unsupported accept header",
		"accept", r.Header.Values(httpx.HeaderAccept),
	)
	httpx.ErrorNotAcceptable(w)
	return false
}

func (s *DOHServer) exchange(dnsMessage []byte, w http.ResponseWriter, r *http.Request) {
	query := new(dns.Msg)
	unpackErr := query.Unpack(dnsMessage)
	if unpackErr != nil {
		logx.WarnForHTTPRequest(s.logger, r, "failed to decode DNS message",
			"error", unpackErr,
		)
		httpx.ErrorBadRequest(w)
		return
	}

	if query.Response {
		logx.WarnForHTTPRequest(s.logger, r, "DNS message is a response, not a query")
		httpx.ErrorBadRequest(w)
		return
	}

	if len(query.Question) == 0 {
		logx.WarnForHTTPRequest(s.logger, r, "DNS message has no questions")
		httpx.ErrorBadRequest(w)
		return
	}

	resp, err := s.relay.Exchange(r.Context(), query)
	if err != nil {
		logx.ErrorForHTTPRequest(s.logger, r, "failed to relay DNS message",
			"error", err,
		)
		httpx.ErrorBadGateway(w)
		return
	}

	bytes, err := resp.Pack()
	if err != nil {
		logx.ErrorForHTTPRequest(s.logger, r, "failed to pack DNS response",
			"error", err,
		)
		httpx.ErrorInternalServerError(w)
		return
	}

	w.Header().Set(httpx.HeaderContentType, httpx.ContentTypeApplicationDNSMessage)

	_, err = w.Write(bytes)
	if err != nil {
		logx.ErrorForHTTPRequest(s.logger, r, "failed to write response",
			"error", err,
		)
	}
}
