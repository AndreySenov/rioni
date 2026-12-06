// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package logx

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/AndreySenov/rioni/internal/httpx"
	"github.com/miekg/dns"
)

func WarnForHTTPRequest(logger *slog.Logger, httpRequest *http.Request, message string, args ...any) {
	logForHTTPRequest(logger, httpRequest, slog.LevelWarn, message, args...)
}

func ErrorForHTTPRequest(logger *slog.Logger, httpRequest *http.Request, message string, args ...any) {
	logForHTTPRequest(logger, httpRequest, slog.LevelError, message, args...)
}

func logForHTTPRequest(logger *slog.Logger, httpRequest *http.Request, level slog.Level, message string, args ...any) {
	args = append(args, slog.Group("http_request", httpx.GetRequestAttrs(httpRequest)...))
	logger.Log(httpRequest.Context(), level, message, args...)
}

func ErrorForDNSRequest(logger *slog.Logger, w dns.ResponseWriter, message string, args ...any) {
	logForDNSRequest(logger, w, slog.LevelError, message, args...)
}

func logForDNSRequest(logger *slog.Logger, w dns.ResponseWriter, level slog.Level, message string, args ...any) {
	args = append(args, "remote_addr", w.RemoteAddr())
	logger.Log(context.Background(), level, message, args...)
}
