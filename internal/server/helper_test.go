// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package server_test

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/httpx"
	"github.com/AndreySenov/rioni/internal/relay"
	"github.com/miekg/dns"
)

var discardLogger = slog.New(slog.DiscardHandler)

func newTestRelay(t *testing.T, upstream http.HandlerFunc) *relay.Relay {
	t.Helper()

	srv := httptest.NewServer(upstream)
	t.Cleanup(srv.Close)

	config := cfg.Default().Rioni
	config.Relay.Upstream = []string{srv.URL}
	config.Relay.Client.DNS = []cfg.DNSAddr{cfg.DNSAddr(netip.MustParseAddrPort("127.0.0.1:53"))}

	return relay.NewRelay(config)
}

func newQuery() *dns.Msg {
	return new(dns.Msg).SetQuestion("example.com.", dns.TypeA)
}

func answerUpstream(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := new(dns.Msg)
	if err := query.Unpack(body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := new(dns.Msg).SetReply(query)
	response.Answer = append(response.Answer, &dns.A{
		Hdr: dns.RR_Header{Name: query.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
		A:   net.IPv4(192, 0, 2, 1),
	})

	packed, err := response.Pack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set(httpx.HeaderContentType, httpx.ContentTypeApplicationDNSMessage)
	_, _ = w.Write(packed)
}

func failingUpstream(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "boom", http.StatusInternalServerError)
}
