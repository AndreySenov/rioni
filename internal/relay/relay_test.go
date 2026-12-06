// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package relay_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/httpx"
	"github.com/AndreySenov/rioni/internal/relay"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/require"
)

func TestExchange(t *testing.T) {
	t.Run("answer", func(t *testing.T) {
		upstream := newUpstream(t, answer)
		r := newRelay(t, upstream)

		query := newQuery()
		response, err := r.Exchange(context.Background(), query)
		require.NoError(t, err)
		require.Equal(t, query.Id, response.Id)
		require.True(t, response.Response)
		require.Len(t, response.Answer, 1)
	})

	t.Run("first successful upstream wins", func(t *testing.T) {
		failing := newUpstream(t, func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "boom", http.StatusInternalServerError)
		})
		slow := newUpstream(t, hang)
		ok := newUpstream(t, answer)
		r := newRelay(t, failing, slow, ok)

		start := time.Now()
		response, err := r.Exchange(context.Background(), newQuery())
		require.NoError(t, err)
		require.Len(t, response.Answer, 1)
		require.Less(t, time.Since(start), 500*time.Millisecond)
	})

	t.Run("server failure does not win over a slower answer", func(t *testing.T) {
		failing := newUpstream(t, dohHandler(rcodeReply(dns.RcodeServerFailure)))
		slow := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(100 * time.Millisecond)
			answer(w, r)
		})
		r := newRelay(t, failing, slow)

		response, err := r.Exchange(context.Background(), newQuery())
		require.NoError(t, err)
		require.Equal(t, dns.RcodeSuccess, response.Rcode)
		require.Len(t, response.Answer, 1)
	})

	t.Run("name error is an answer", func(t *testing.T) {
		upstream := newUpstream(t, dohHandler(rcodeReply(dns.RcodeNameError)))
		r := newRelay(t, upstream)

		response, err := r.Exchange(context.Background(), newQuery())
		require.NoError(t, err)
		require.Equal(t, dns.RcodeNameError, response.Rcode)
	})

	t.Run("all upstreams fail", func(t *testing.T) {
		first := newUpstream(t, func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "boom", http.StatusInternalServerError)
		})
		second := newUpstream(t, func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "bad", http.StatusBadRequest)
		})
		r := newRelay(t, first, second)

		_, err := r.Exchange(context.Background(), newQuery())
		require.ErrorContains(t, err, first.URL)
		require.ErrorContains(t, err, second.URL)
		require.ErrorContains(t, err, "500")
		require.ErrorContains(t, err, "400")
	})

	t.Run("timeout", func(t *testing.T) {
		upstream := newUpstream(t, hang)
		config := newConfig(upstream)
		config.Relay.Client.Timeout = 100 * time.Millisecond
		r := relay.NewRelay(config)

		_, err := r.Exchange(context.Background(), newQuery())
		require.ErrorIs(t, err, context.DeadlineExceeded)
	})

	t.Run("canceled context", func(t *testing.T) {
		upstream := newUpstream(t, answer)
		r := newRelay(t, upstream)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := r.Exchange(ctx, newQuery())
		require.ErrorIs(t, err, context.Canceled)
	})

	t.Run("query is a response", func(t *testing.T) {
		upstream := newUpstream(t, answer)
		r := newRelay(t, upstream)

		query := newQuery()
		query.Response = true

		_, err := r.Exchange(context.Background(), query)
		require.ErrorContains(t, err, "query is a response")
	})

	t.Run("no upstream", func(t *testing.T) {
		r := relay.NewRelay(cfg.Default().Rioni)

		_, err := r.Exchange(context.Background(), newQuery())
		require.ErrorContains(t, err, "no upstream configured")
	})
}

func TestExchangeInvalidUpstreamResponse(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		err     string
	}{
		{
			name: "query instead of answer",
			handler: dohHandler(func(query *dns.Msg) *dns.Msg {
				return query
			}),
			err: "upstream returned query instead of answer",
		},
		{
			name: "id mismatch",
			handler: dohHandler(func(query *dns.Msg) *dns.Msg {
				response := reply(query)
				response.Id++
				return response
			}),
			err: "upstream answer id mismatch",
		},
		{
			name:    "server failure",
			handler: dohHandler(rcodeReply(dns.RcodeServerFailure)),
			err:     "upstream answered SERVFAIL",
		},
		{
			name:    "refused",
			handler: dohHandler(rcodeReply(dns.RcodeRefused)),
			err:     "upstream answered REFUSED",
		},
		{
			name: "unexpected content type",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set(httpx.HeaderContentType, "application/json")
				_, _ = w.Write([]byte("{}"))
			},
			err: "unexpected upstream response content type",
		},
		{
			name: "empty body",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set(httpx.HeaderContentType, httpx.ContentTypeApplicationDNSMessage)
			},
			err: "upstream response body is empty",
		},
		{
			name: "malformed DNS message",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set(httpx.HeaderContentType, httpx.ContentTypeApplicationDNSMessage)
				_, _ = w.Write([]byte{1, 2, 3})
			},
			err: "dns: overflow unpacking uint16",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upstream := newUpstream(t, tt.handler)
			r := newRelay(t, upstream)

			_, err := r.Exchange(context.Background(), newQuery())
			require.ErrorContains(t, err, tt.err)
		})
	}
}

func TestExchangeReadLimit(t *testing.T) {
	const readLimit = 32

	body := make([]byte, readLimit+1)

	t.Run("known content length", func(t *testing.T) {
		upstream := newUpstream(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set(httpx.HeaderContentType, httpx.ContentTypeApplicationDNSMessage)
			_, _ = w.Write(body)
		})
		config := newConfig(upstream)
		config.Relay.Client.ReadLimit = readLimit
		r := relay.NewRelay(config)

		_, err := r.Exchange(context.Background(), newQuery())
		require.ErrorContains(t, err, "upstream response body size 33 exceeds read limit 32")
	})

	t.Run("unknown content length", func(t *testing.T) {
		upstream := newUpstream(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set(httpx.HeaderContentType, httpx.ContentTypeApplicationDNSMessage)
			w.(http.Flusher).Flush()
			_, _ = w.Write(body)
		})
		config := newConfig(upstream)
		config.Relay.Client.ReadLimit = readLimit
		r := relay.NewRelay(config)

		_, err := r.Exchange(context.Background(), newQuery())
		require.ErrorContains(t, err, "upstream response body exceeds read limit 32")
	})
}

func newUpstream(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	return srv
}

func newConfig(upstreams ...*httptest.Server) cfg.Rioni {
	config := cfg.Default().Rioni
	config.Relay.Client.DNS = []cfg.DNSAddr{cfg.DNSAddr(netip.MustParseAddrPort("127.0.0.1:53"))}
	for _, upstream := range upstreams {
		config.Relay.Upstream = append(config.Relay.Upstream, upstream.URL)
	}
	return config
}

func newRelay(t *testing.T, upstreams ...*httptest.Server) *relay.Relay {
	t.Helper()
	return relay.NewRelay(newConfig(upstreams...))
}

func newQuery() *dns.Msg {
	return new(dns.Msg).SetQuestion("example.com.", dns.TypeA)
}

func reply(query *dns.Msg) *dns.Msg {
	response := new(dns.Msg).SetReply(query)
	response.Answer = append(response.Answer, &dns.A{
		Hdr: dns.RR_Header{Name: query.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
		A:   net.IPv4(192, 0, 2, 1),
	})
	return response
}

var answer = dohHandler(reply)

func rcodeReply(rcode int) func(query *dns.Msg) *dns.Msg {
	return func(query *dns.Msg) *dns.Msg {
		return new(dns.Msg).SetRcode(query, rcode)
	}
}

func hang(_ http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	<-r.Context().Done()
}

func dohHandler(replayFn func(query *dns.Msg) *dns.Msg) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		packed, err := replayFn(query).Pack()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set(httpx.HeaderContentType, httpx.ContentTypeApplicationDNSMessage)
		_, _ = w.Write(packed)
	}
}
