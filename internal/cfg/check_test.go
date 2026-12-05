// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package cfg_test

import (
	"net/netip"
	"testing"
	"time"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/stretchr/testify/require"
)

func TestCheck(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		config := createConfig()
		err := cfg.Check(config)
		require.NoError(t, err)
	})

	t.Run("missing upstream", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Relay.Upstream = nil
		err := cfg.Check(config)
		require.EqualError(t, err, "relay configuration error: at least one upstream DNS-over-HTTPS server must be configured")
	})

	t.Run("missing client dns", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Relay.Client.DNS = nil
		err := cfg.Check(config)
		require.EqualError(t, err, "relay client configuration error: at least one DNS server must be configured to resolve upstream domains")
	})

	t.Run("http enabled missing address", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.HTTP.Address = ""
		err := cfg.Check(config)
		require.EqualError(t, err, "DNS-over-HTTPS server configuration error: listen address must be specified")
	})

	t.Run("http enabled missing cert file", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.HTTP.TLS.CertFile = ""
		err := cfg.Check(config)
		require.EqualError(t, err, "DNS-over-HTTPS server TLS configuration error: certificate file path must be specified")
	})

	t.Run("http enabled missing key file", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.HTTP.TLS.KeyFile = ""
		err := cfg.Check(config)
		require.EqualError(t, err, "DNS-over-HTTPS server TLS configuration error: private key file path must be specified")
	})

	t.Run("dns enabled missing address", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.DNS.Address = ""
		err := cfg.Check(config)
		require.EqualError(t, err, "DNS server configuration error: listen address must be specified")
	})

	t.Run("http disabled no validation", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.HTTP.Enable = false
		config.Rioni.Server.HTTP.Address = ""
		err := cfg.Check(config)
		require.NoError(t, err)
	})

	t.Run("dns disabled no validation", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.DNS.Enable = false
		config.Rioni.Server.DNS.Address = ""
		err := cfg.Check(config)
		require.NoError(t, err)
	})

	t.Run("log format", func(t *testing.T) {
		config := createConfig()

		config.Rioni.Log.Format = "json"
		err := cfg.Check(config)
		require.NoError(t, err)

		config.Rioni.Log.Format = "text"
		err = cfg.Check(config)
		require.NoError(t, err)
	})

	t.Run("invalid log format", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Log.Format = "invalid"
		err := cfg.Check(config)
		require.EqualError(t, err, "log configuration error: unsupported log format invalid, specify json or text")
	})

	t.Run("client timeout must be positive", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Relay.Client.Timeout = 0
		err := cfg.Check(config)
		require.EqualError(t, err, "relay client configuration error: timeout must be positive, got 0s")
	})

	t.Run("client DNS timeout must be positive", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Relay.Client.DNSTimeout = 0
		err := cfg.Check(config)
		require.EqualError(t, err, "relay client configuration error: dns-timeout must be positive, got 0s")
	})

	t.Run("client read limit must be positive", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Relay.Client.ReadLimit = 0
		err := cfg.Check(config)
		require.EqualError(t, err, "relay client configuration error: read-limit must be positive, got 0")
	})

	t.Run("http read limit must be positive", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.HTTP.ReadLimit = -1
		err := cfg.Check(config)
		require.EqualError(t, err, "DNS-over-HTTPS server configuration error: read-limit must be positive, got -1")
	})

	t.Run("http timeout must be positive", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.HTTP.IdleTimeout = -time.Second
		err := cfg.Check(config)
		require.EqualError(t, err, "DNS-over-HTTPS server configuration error: idle-timeout must be positive, got -1s")
	})

	t.Run("dns timeout must be positive", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.DNS.WriteTimeout = -time.Second
		err := cfg.Check(config)
		require.EqualError(t, err, "DNS server configuration error: write-timeout must be positive, got -1s")
	})

	t.Run("zero http timeout is forbidden", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.HTTP.ReadHeaderTimeout = 0
		err := cfg.Check(config)
		require.EqualError(t, err, "DNS-over-HTTPS server configuration error: read-header-timeout must be positive, got 0s")
	})

	t.Run("zero dns timeout is forbidden", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.DNS.ReadTimeout = 0
		err := cfg.Check(config)
		require.EqualError(t, err, "DNS server configuration error: read-timeout must be positive, got 0s")
	})

	t.Run("timeouts of disabled servers are not checked", func(t *testing.T) {
		config := createConfig()
		config.Rioni.Server.HTTP.Enable = false
		config.Rioni.Server.HTTP.ReadTimeout = 0
		config.Rioni.Server.DNS.Enable = false
		config.Rioni.Server.DNS.ReadTimeout = 0
		err := cfg.Check(config)
		require.NoError(t, err)
	})
}

func createConfig() cfg.Config {
	config := cfg.Default()
	config.Rioni.Relay.Upstream = []string{"https://dns.google/dns-query"}
	config.Rioni.Relay.Client.DNS = []cfg.DNSAddr{cfg.DNSAddr(netip.MustParseAddrPort("8.8.8.8:53"))}
	config.Rioni.Server.HTTP.TLS.CertFile = "/tmp/cert.pem"
	config.Rioni.Server.HTTP.TLS.KeyFile = "/tmp/key.pem"
	return config
}
