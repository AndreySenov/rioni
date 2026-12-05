// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package cfg_test

import (
	"net/netip"
	"testing"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/stretchr/testify/require"
)

func TestParseAddrPort(t *testing.T) {
	const defaultPort = 8080

	valid := []struct {
		name     string
		input    string
		expected string
	}{
		{"ipv4", "1.1.1.1", "1.1.1.1:8080"},
		{"ipv4 with port", "1.1.1.1:5353", "1.1.1.1:5353"},
		{"ipv6", "2001:4860:4860::8888", "[2001:4860:4860::8888]:8080"},
		{"ipv6 in brackets", "[2001:4860:4860::8888]", "[2001:4860:4860::8888]:8080"},
		{"ipv6 with port", "[2001:4860:4860::8888]:5353", "[2001:4860:4860::8888]:5353"},
		{"ipv6 loopback in brackets", "[::1]", "[::1]:8080"},
		{"spaces", " 1.1.1.1 ", "1.1.1.1:8080"},
	}

	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			addrPort, err := cfg.ParseAddrPort(tt.input, defaultPort)
			require.NoError(t, err)
			require.Equal(t, netip.MustParseAddrPort(tt.expected), addrPort)
		})
	}

	invalid := []struct {
		name  string
		input string
	}{
		{"empty string", ""},
		{"hostname", "dns.google"},
		{"hostname with port", "dns.google:53"},
		{"empty port", "1.1.1.1:"},
		{"zero port", "1.1.1.1:0"},
		{"port out of range", "1.1.1.1:65536"},
		{"ipv6 with trailing colon", "2001:4860:4860::8888:53:"},
		{"unclosed bracket", "[::1"},
	}

	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			_, err := cfg.ParseAddrPort(tt.input, defaultPort)
			require.ErrorContains(t, err, "invalid address")
		})
	}
}

func TestDNSAddrUnmarshalText(t *testing.T) {
	t.Run("default port is 53", func(t *testing.T) {
		var addr cfg.DNSAddr
		require.NoError(t, addr.UnmarshalText([]byte("1.1.1.1")))
		require.Equal(t, netip.MustParseAddrPort("1.1.1.1:53"), netip.AddrPort(addr))
	})

	t.Run("explicit port is kept", func(t *testing.T) {
		var addr cfg.DNSAddr
		require.NoError(t, addr.UnmarshalText([]byte("[::1]:5353")))
		require.Equal(t, netip.MustParseAddrPort("[::1]:5353"), netip.AddrPort(addr))
	})

	t.Run("invalid address", func(t *testing.T) {
		var addr cfg.DNSAddr
		require.ErrorContains(t, addr.UnmarshalText([]byte("dns.google")), "invalid address")
	})
}

func dnsAddrs(t *testing.T, addresses ...string) []cfg.DNSAddr {
	t.Helper()

	addrs := make([]cfg.DNSAddr, 0, len(addresses))
	for _, address := range addresses {
		var addr cfg.DNSAddr
		require.NoError(t, addr.UnmarshalText([]byte(address)))
		addrs = append(addrs, addr)
	}

	return addrs
}
