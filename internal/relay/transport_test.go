// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package relay_test

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/relay"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/require"
)

const upstreamHost = "upstream.test"

func TestTransportResolvesUpstreamHost(t *testing.T) {
	t.Run("first server is used", func(t *testing.T) {
		first := newDNSServer(t)
		second := newDNSServer(t)

		requireUpstreamReachable(t, first.address, second.address)
		require.Positive(t, first.queries.Load())
		require.Zero(t, second.queries.Load())
	})

	t.Run("unreachable server is skipped", func(t *testing.T) {
		second := newDNSServer(t)

		requireUpstreamReachable(t, unreachableAddress(t), second.address)
		require.Positive(t, second.queries.Load())
	})

	t.Run("all servers are unreachable", func(t *testing.T) {
		client := newClient(unreachableAddress(t), unreachableAddress(t))

		_, err := client.Get(upstreamURL(t, newHostUpstream(t)))
		require.ErrorContains(t, err, "lookup "+upstreamHost)
	})
}

func requireUpstreamReachable(t *testing.T, dnsServers ...string) {
	t.Helper()

	client := newClient(dnsServers...)

	resp, err := client.Get(upstreamURL(t, newHostUpstream(t)))
	require.NoError(t, err)
	_ = resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func newClient(dnsServers ...string) *http.Client {
	config := cfg.Default().Rioni.Relay.Client
	for _, dnsServer := range dnsServers {
		config.DNS = append(config.DNS, cfg.DNSAddr(netip.MustParseAddrPort(dnsServer)))
	}

	return &http.Client{
		Transport: relay.NewTransport(config),
		Timeout:   5 * time.Second,
	}
}

func newHostUpstream(t *testing.T) *httptest.Server {
	t.Helper()
	return newUpstream(t, func(http.ResponseWriter, *http.Request) {})
}

func upstreamURL(t *testing.T, upstream *httptest.Server) string {
	t.Helper()

	u, err := url.Parse(upstream.URL)
	require.NoError(t, err)
	u.Host = net.JoinHostPort(upstreamHost, u.Port())

	return u.String()
}

func unreachableAddress(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	return address
}

type testDNSServer struct {
	address string
	queries atomic.Int32
}

func newDNSServer(t *testing.T) *testDNSServer {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	srv := &testDNSServer{address: listener.Addr().String()}

	started := make(chan struct{})
	server := &dns.Server{
		Listener:          listener,
		Handler:           dns.HandlerFunc(srv.handle),
		NotifyStartedFunc: func() { close(started) },
	}
	go func() { _ = server.ActivateAndServe() }()
	<-started
	t.Cleanup(func() { _ = server.Shutdown() })

	return srv
}

func (s *testDNSServer) handle(w dns.ResponseWriter, query *dns.Msg) {
	s.queries.Add(1)

	response := new(dns.Msg).SetReply(query)
	question := query.Question[0]
	switch {
	case question.Name != dns.Fqdn(upstreamHost):
		response.SetRcode(query, dns.RcodeNameError)
	case question.Qtype == dns.TypeA:
		response.Answer = append(response.Answer, &dns.A{
			Hdr: dns.RR_Header{Name: question.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
			A:   net.IPv4(127, 0, 0, 1),
		})
	}

	_ = w.WriteMsg(response)
}
