// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package server_test

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/httpx"
	"github.com/AndreySenov/rioni/internal/server"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/require"
)

const dohURI = "/dns-query"

func TestDOHServerAnswers(t *testing.T) {
	srv := newTestDOHServer(t, answerUpstream)
	query := newQuery()

	tests := []struct {
		name    string
		request *http.Request
	}{
		{"POST", newPostRequest(t, pack(t, query))},
		{"GET", newGetRequest(pack(t, query))},
		{"POST with content type parameters", withHeader(newPostRequest(t, pack(t, query)), httpx.HeaderContentType, "application/dns-message; charset=binary")},
		{"POST with wildcard accept", withHeader(newPostRequest(t, pack(t, query)), httpx.HeaderAccept, "*/*")},
		{"POST chunked", newPostRequestWithoutContentLength(t, pack(t, query))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, tt.request)

			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, httpx.ContentTypeApplicationDNSMessage, rec.Header().Get(httpx.HeaderContentType))

			response := new(dns.Msg)
			require.NoError(t, response.Unpack(rec.Body.Bytes()))
			require.Equal(t, query.Id, response.Id)
			require.Len(t, response.Answer, 1)
		})
	}
}

func TestDOHServerRejects(t *testing.T) {
	srv := newTestDOHServer(t, answerUpstream)

	responseMsg := newQuery()
	responseMsg.Response = true

	noQuestions := new(dns.Msg)
	noQuestions.Id = dns.Id()

	tooLarge := make([]byte, cfg.Default().Rioni.Server.HTTP.ReadLimit+1)

	tests := []struct {
		name    string
		request *http.Request
		status  int
	}{
		{"unsupported method", httptest.NewRequest(http.MethodPut, dohURI, nil), http.StatusMethodNotAllowed},
		{"unknown path", httptest.NewRequest(http.MethodGet, "/other", nil), http.StatusNotFound},
		{"not acceptable", withHeader(newPostRequest(t, pack(t, newQuery())), httpx.HeaderAccept, "application/json"), http.StatusNotAcceptable},
		{"unsupported content type", withHeader(newPostRequest(t, pack(t, newQuery())), httpx.HeaderContentType, "application/json"), http.StatusUnsupportedMediaType},
		{"empty body", newPostRequest(t, nil), http.StatusBadRequest},
		{"too large body", newPostRequest(t, tooLarge), http.StatusRequestEntityTooLarge},
		{"too large chunked body", newPostRequestWithoutContentLength(t, tooLarge), http.StatusRequestEntityTooLarge},
		{"missing dns parameter", httptest.NewRequest(http.MethodGet, dohURI, nil), http.StatusBadRequest},
		{"invalid base64", httptest.NewRequest(http.MethodGet, dohURI+"?dns=***", nil), http.StatusBadRequest},
		{"malformed DNS message", newPostRequest(t, []byte{1, 2, 3}), http.StatusBadRequest},
		{"DNS response instead of query", newPostRequest(t, pack(t, responseMsg)), http.StatusBadRequest},
		{"no questions", newGetRequest(pack(t, noQuestions)), http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, tt.request)

			require.Equal(t, tt.status, rec.Code)
		})
	}

	t.Run("allow header", func(t *testing.T) {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, dohURI, nil))

		require.Equal(t, "GET, HEAD, POST", rec.Header().Get("Allow"))
	})
}

func TestDOHServerUpstreamFailure(t *testing.T) {
	srv := newTestDOHServer(t, failingUpstream)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, newPostRequest(t, pack(t, newQuery())))

	require.Equal(t, http.StatusBadGateway, rec.Code)
}

func newTestDOHServer(t *testing.T, upstream http.HandlerFunc) *server.DOHServer {
	t.Helper()
	return server.NewDOHServer(discardLogger, cfg.Default().Rioni.Server.HTTP, newTestRelay(t, upstream))
}

func pack(t *testing.T, msg *dns.Msg) []byte {
	t.Helper()

	packed, err := msg.Pack()
	require.NoError(t, err)

	return packed
}

func newPostRequest(t *testing.T, body []byte) *http.Request {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, dohURI, bytes.NewReader(body))
	request.Header.Set(httpx.HeaderContentType, httpx.ContentTypeApplicationDNSMessage)
	request.Header.Set(httpx.HeaderAccept, httpx.ContentTypeApplicationDNSMessage)

	return request
}

func newPostRequestWithoutContentLength(t *testing.T, body []byte) *http.Request {
	t.Helper()

	request := newPostRequest(t, nil)
	request.Body = io.NopCloser(bytes.NewReader(body))
	request.ContentLength = -1

	return request
}

func newGetRequest(dnsMessage []byte) *http.Request {
	return httptest.NewRequest(http.MethodGet, dohURI+"?dns="+base64.RawURLEncoding.EncodeToString(dnsMessage), nil)
}

func withHeader(request *http.Request, key, value string) *http.Request {
	request.Header.Set(key, value)
	return request
}
