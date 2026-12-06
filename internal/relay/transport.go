// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package relay

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/AndreySenov/rioni/internal/cfg"
)

func NewTransport(config cfg.Client) *http.Transport {
	dnsServers := dnsServerAddresses(config)

	resolver := &net.Resolver{
		// Dial is used only by the Go resolver: without PreferGo the system
		// resolver may be chosen, and the configured DNS servers are ignored.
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

func dnsServerAddresses(config cfg.Client) []string {
	addresses := make([]string, 0, len(config.DNS))
	for _, dnsServer := range config.DNS {
		addresses = append(addresses, netip.AddrPort(dnsServer).String())
	}
	return addresses
}
