// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package server_test

import (
	"net"
	"net/http"
	"testing"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/server"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/require"
)

func TestDNSServerAnswers(t *testing.T) {
	srv := newTestDNSServer(t, answerUpstream)
	query := newQuery()

	w := &testResponseWriter{}
	srv.ServeDNS(w, query)

	require.NotNil(t, w.msg)
	require.Equal(t, query.Id, w.msg.Id)
	require.Equal(t, dns.RcodeSuccess, w.msg.Rcode)
	require.Len(t, w.msg.Answer, 1)
}

func TestDNSServerUpstreamFailure(t *testing.T) {
	srv := newTestDNSServer(t, failingUpstream)
	query := newQuery()

	w := &testResponseWriter{}
	srv.ServeDNS(w, query)

	require.NotNil(t, w.msg)
	require.Equal(t, query.Id, w.msg.Id)
	require.Equal(t, dns.RcodeServerFailure, w.msg.Rcode)
	require.Equal(t, query.Question, w.msg.Question)
}

func newTestDNSServer(t *testing.T, upstream http.HandlerFunc) *server.DNSServer {
	t.Helper()
	return server.NewDNSServer(discardLogger, cfg.Default().Rioni.Server.DNS, newTestRelay(t, upstream))
}

type testResponseWriter struct {
	dns.ResponseWriter
	msg *dns.Msg
}

func (w *testResponseWriter) WriteMsg(msg *dns.Msg) error {
	w.msg = msg
	return nil
}

func (w *testResponseWriter) RemoteAddr() net.Addr {
	return &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 5353}
}
