// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package relay

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/AndreySenov/rioni/internal/cfg"
)

func NewTransport(config cfg.Client) *http.Transport {
	dnsServers := normalizeDNSServers(config)

	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialDNSServer(ctx, dnsServers, config.DNSTimeout)
		},
	}

	dialer := &net.Dialer{
		Resolver: resolver,
		Timeout:  config.Timeout,
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = dialer.DialContext

	return transport
}

func dialDNSServer(ctx context.Context, dnsServers []string, timeout time.Duration) (net.Conn, error) {
	if len(dnsServers) == 0 {
		return nil, errors.New("no DNS servers configured")
	}

	dialer := net.Dialer{Timeout: timeout}

	var errs []error
	for _, dnsServer := range dnsServers {
		conn, err := dialer.DialContext(ctx, "tcp", dnsServer)
		if err == nil {
			return conn, nil
		}

		errs = append(errs, err)
		if ctx.Err() != nil {
			break
		}
	}

	return nil, fmt.Errorf("failed to dial DNS servers: %w", errors.Join(errs...))
}

func normalizeDNSServers(config cfg.Client) []string {
	const defaultPort = "53"

	dnsServers := make([]string, 0, len(config.DNS))
	for _, dnsServer := range config.DNS {
		if dnsServer == "" {
			continue
		}

		if _, _, err := net.SplitHostPort(dnsServer); err != nil {
			dnsServer = net.JoinHostPort(dnsServer, defaultPort)
		}

		dnsServers = append(dnsServers, dnsServer)
	}

	return dnsServers
}
