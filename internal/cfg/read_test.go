// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package cfg_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/stretchr/testify/require"
)

func TestReadEnv(t *testing.T) {
	t.Run("empty env", func(t *testing.T) {
		config, err := cfg.ReadEnv()
		require.NoError(t, err)
		require.Equal(t, cfg.Default(), config)
	})

	t.Run("non-empty env", func(t *testing.T) {
		t.Setenv(cfg.EnvRioniRelayUpstream, "https://upstream-1.example,https://upstream-2.example")
		t.Setenv(cfg.EnvRioniRelayClientDNS, "1.1.1.1:53,8.8.8.8:53")
		t.Setenv(cfg.EnvRioniRelayClientTimeout, "7s")
		t.Setenv(cfg.EnvRioniRelayClientReadLimit, "2mb")
		t.Setenv(cfg.EnvRioniRelayClientDNSTimeout, "1500ms")

		t.Setenv(cfg.EnvRioniServerHTTPEnable, "false")
		t.Setenv(cfg.EnvRioniServerHTTPAddress, "127.0.0.1:8443")
		t.Setenv(cfg.EnvRioniServerHTTPReadHeaderTimeout, "6s")
		t.Setenv(cfg.EnvRioniServerHTTPReadTimeout, "11s")
		t.Setenv(cfg.EnvRioniServerHTTPReadLimit, "96kb")
		t.Setenv(cfg.EnvRioniServerHTTPWriteTimeout, "12s")
		t.Setenv(cfg.EnvRioniServerHTTPIdleTimeout, "33s")
		t.Setenv(cfg.EnvRioniServerHTTPTLSCertFile, "/tmp/cert.pem")
		t.Setenv(cfg.EnvRioniServerHTTPTLSKeyFile, "/tmp/key.pem")
		t.Setenv(cfg.EnvRioniServerHTTPTLSBuildSelfSigned, "false")

		t.Setenv(cfg.EnvRioniServerDNSEnable, "false")
		t.Setenv(cfg.EnvRioniServerDNSAddress, "127.0.0.1:1053")
		t.Setenv(cfg.EnvRioniServerDNSReadTimeout, "3s")
		t.Setenv(cfg.EnvRioniServerDNSWriteTimeout, "4s")
		t.Setenv(cfg.EnvRioniLogFormat, "json")

		config, err := cfg.ReadEnv()
		require.NoError(t, err)

		relay := config.Rioni.Relay
		require.Equal(t, []string{"https://upstream-1.example", "https://upstream-2.example"}, relay.Upstream)
		require.Equal(t, dnsAddrs(t, "1.1.1.1:53", "8.8.8.8:53"), relay.Client.DNS)
		require.Equal(t, 7*time.Second, relay.Client.Timeout)
		require.Equal(t, 2*cfg.MB, relay.Client.ReadLimit)
		require.Equal(t, 1500*time.Millisecond, relay.Client.DNSTimeout)

		http := config.Rioni.Server.HTTP
		require.False(t, http.Enable)
		require.Equal(t, "127.0.0.1:8443", http.Address)
		require.Equal(t, 6*time.Second, http.ReadHeaderTimeout)
		require.Equal(t, 11*time.Second, http.ReadTimeout)
		require.Equal(t, 96*cfg.KB, http.ReadLimit)
		require.Equal(t, 12*time.Second, http.WriteTimeout)
		require.Equal(t, 33*time.Second, http.IdleTimeout)
		require.Equal(t, "/tmp/cert.pem", http.TLS.CertFile)
		require.Equal(t, "/tmp/key.pem", http.TLS.KeyFile)
		require.False(t, http.TLS.BuildSelfSigned)

		dns := config.Rioni.Server.DNS
		require.False(t, dns.Enable)
		require.Equal(t, "127.0.0.1:1053", dns.Address)
		require.Equal(t, 3*time.Second, dns.ReadTimeout)
		require.Equal(t, 4*time.Second, dns.WriteTimeout)

		require.Equal(t, "json", config.Rioni.Log.Format)
	})

	t.Run("empty variable is ignored", func(t *testing.T) {
		t.Setenv(cfg.EnvRioniServerDNSAddress, "")

		config, err := cfg.ReadEnv()
		require.NoError(t, err)
		require.Equal(t, ":53", config.Rioni.Server.DNS.Address)
	})

	t.Run("invalid values", func(t *testing.T) {
		for name, value := range map[string]string{
			cfg.EnvRioniRelayClientTimeout:    "5x",
			cfg.EnvRioniRelayClientReadLimit:  "64k",
			cfg.EnvRioniRelayClientDNSTimeout: "1y",
			cfg.EnvRioniRelayClientDNS:        "dns.google",
			cfg.EnvRioniServerHTTPEnable:      "ture",
		} {
			t.Run(name, func(t *testing.T) {
				t.Setenv(name, value)

				_, err := cfg.ReadEnv()
				require.ErrorContains(t, err, value)
			})
		}
	})
}

func TestReadEnvToTarget(t *testing.T) {
	config, err := cfg.ReadFile("../../configs/rioni.cfg.yml")
	require.NoError(t, err)

	t.Setenv(cfg.EnvRioniRelayUpstream, "https://upstream-env.example")
	t.Setenv(cfg.EnvRioniRelayClientTimeout, "8s")
	t.Setenv(cfg.EnvRioniRelayClientReadLimit, "3mb")
	t.Setenv(cfg.EnvRioniRelayClientDNSTimeout, "2s")
	t.Setenv(cfg.EnvRioniServerHTTPEnable, "false")
	t.Setenv(cfg.EnvRioniServerHTTPAddress, "127.0.0.1:9443")
	t.Setenv(cfg.EnvRioniServerHTTPReadHeaderTimeout, "7s")
	t.Setenv(cfg.EnvRioniServerHTTPReadTimeout, "15s")
	t.Setenv(cfg.EnvRioniServerHTTPReadLimit, "128kb")
	t.Setenv(cfg.EnvRioniServerHTTPWriteTimeout, "13s")
	t.Setenv(cfg.EnvRioniServerHTTPIdleTimeout, "35s")
	t.Setenv(cfg.EnvRioniServerHTTPTLSBuildSelfSigned, "false")
	t.Setenv(cfg.EnvRioniServerDNSEnable, "false")
	t.Setenv(cfg.EnvRioniServerDNSAddress, "127.0.0.1:2053")
	t.Setenv(cfg.EnvRioniServerDNSReadTimeout, "5s")
	t.Setenv(cfg.EnvRioniServerDNSWriteTimeout, "6s")
	t.Setenv(cfg.EnvRioniLogFormat, "json")

	config, err = cfg.ReadEnvToTarget(config)
	require.NoError(t, err)

	relay := config.Rioni.Relay
	require.Equal(t, []string{"https://upstream-env.example"}, relay.Upstream)
	require.Equal(t, 8*time.Second, relay.Client.Timeout)
	require.Equal(t, 3*cfg.MB, relay.Client.ReadLimit)
	require.Equal(t, 2*time.Second, relay.Client.DNSTimeout)
	require.Equal(t, dnsAddrs(t, "8.8.8.8", "1.1.1.1"), relay.Client.DNS, "not set in env, file value kept")

	http := config.Rioni.Server.HTTP
	require.False(t, http.Enable)
	require.Equal(t, "127.0.0.1:9443", http.Address)
	require.Equal(t, 7*time.Second, http.ReadHeaderTimeout)
	require.Equal(t, 15*time.Second, http.ReadTimeout)
	require.Equal(t, 128*cfg.KB, http.ReadLimit)
	require.Equal(t, 13*time.Second, http.WriteTimeout)
	require.Equal(t, 35*time.Second, http.IdleTimeout)
	require.Equal(t, "tls/rioni.crt", http.TLS.CertFile, "not set in env, file value kept")
	require.Equal(t, "tls/rioni.key", http.TLS.KeyFile, "not set in env, file value kept")
	require.False(t, http.TLS.BuildSelfSigned)

	dns := config.Rioni.Server.DNS
	require.False(t, dns.Enable)
	require.Equal(t, "127.0.0.1:2053", dns.Address)
	require.Equal(t, 5*time.Second, dns.ReadTimeout)
	require.Equal(t, 6*time.Second, dns.WriteTimeout)

	require.Equal(t, "json", config.Rioni.Log.Format)
}

func TestReadEnvToTargetKeepsFileValues(t *testing.T) {
	path := writeConfigFile(t, `
rioni:
  relay:
    upstream:
      - https://upstream-file.example
    client:
      timeout: 9s
      read-limit: 2mb
      dns:
        - 9.9.9.9
      dns-timeout: 3s
  server:
    http:
      enable: false
      address: 127.0.0.1:18444
      read-header-timeout: 3s
      read-timeout: 4s
      read-limit: 32kb
      write-timeout: 6s
      tls:
        cert-file: tls/file.crt
        key-file: tls/file.key
        build-self-signed: false
    dns:
      enable: false
      address: 127.0.0.1:15400
      read-timeout: 1s
  log:
    format: json
`)

	config, err := cfg.ReadFile(path)
	require.NoError(t, err)

	config, err = cfg.ReadEnvToTarget(config)
	require.NoError(t, err)

	relay := config.Rioni.Relay
	require.Equal(t, []string{"https://upstream-file.example"}, relay.Upstream)
	require.Equal(t, 9*time.Second, relay.Client.Timeout)
	require.Equal(t, 2*cfg.MB, relay.Client.ReadLimit)
	require.Equal(t, dnsAddrs(t, "9.9.9.9"), relay.Client.DNS)
	require.Equal(t, 3*time.Second, relay.Client.DNSTimeout)

	http := config.Rioni.Server.HTTP
	require.False(t, http.Enable)
	require.Equal(t, "127.0.0.1:18444", http.Address)
	require.Equal(t, 3*time.Second, http.ReadHeaderTimeout)
	require.Equal(t, 4*time.Second, http.ReadTimeout)
	require.Equal(t, 32*cfg.KB, http.ReadLimit)
	require.Equal(t, 6*time.Second, http.WriteTimeout)
	require.Equal(t, 30*time.Second, http.IdleTimeout, "missing in file, default expected")
	require.Equal(t, "tls/file.crt", http.TLS.CertFile)
	require.Equal(t, "tls/file.key", http.TLS.KeyFile)
	require.False(t, http.TLS.BuildSelfSigned)

	dns := config.Rioni.Server.DNS
	require.False(t, dns.Enable)
	require.Equal(t, "127.0.0.1:15400", dns.Address)
	require.Equal(t, time.Second, dns.ReadTimeout)
	require.Equal(t, 2*time.Second, dns.WriteTimeout, "missing in file, default expected")

	require.Equal(t, "json", config.Rioni.Log.Format)
}

func TestReadEnvToTargetMixesFileEnvAndDefaults(t *testing.T) {
	path := writeConfigFile(t, `
rioni:
  server:
    dns:
      address: 127.0.0.1:15400
      read-timeout: 1s
`)
	t.Setenv(cfg.EnvRioniServerDNSAddress, "127.0.0.1:2053")

	config, err := cfg.ReadFile(path)
	require.NoError(t, err)

	config, err = cfg.ReadEnvToTarget(config)
	require.NoError(t, err)

	dns := config.Rioni.Server.DNS
	require.Equal(t, "127.0.0.1:2053", dns.Address, "environment overrides file")
	require.Equal(t, time.Second, dns.ReadTimeout, "file value kept")
	require.Equal(t, 2*time.Second, dns.WriteTimeout, "default for missing value")
	require.True(t, dns.Enable, "default for missing value")
}

func TestReadFile(t *testing.T) {
	t.Run("file exists", func(t *testing.T) {
		config, err := cfg.ReadFile("../../configs/rioni.cfg.yml")
		require.NoError(t, err)

		expected := cfg.Default()
		expected.Rioni.Relay.Upstream = []string{"https://dns.google/dns-query", "https://cloudflare-dns.com/dns-query"}
		expected.Rioni.Relay.Client.DNS = dnsAddrs(t, "8.8.8.8", "1.1.1.1")
		expected.Rioni.Server.HTTP.TLS.CertFile = "tls/rioni.crt"
		expected.Rioni.Server.HTTP.TLS.KeyFile = "tls/rioni.key"
		require.Equal(t, expected, config)
	})

	t.Run("invalid values", func(t *testing.T) {
		for name, content := range map[string]string{
			"duration": "rioni: {relay: {client: {timeout: 5x}}}",
			"size":     "rioni: {server: {http: {read-limit: 64k}}}",
			"bool":     "rioni: {server: {dns: {enable: ture}}}",
			"dns":      "rioni: {relay: {client: {dns: [dns.google]}}}",
		} {
			t.Run(name, func(t *testing.T) {
				_, err := cfg.ReadFile(writeConfigFile(t, content))
				require.Error(t, err)
			})
		}
	})

	t.Run("file does not exist", func(t *testing.T) {
		config, err := cfg.ReadFile("non-existent.yaml")
		require.Error(t, err)
		require.ErrorIs(t, err, os.ErrNotExist)
		require.Zero(t, config)
	})
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "rioni.cfg.yml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}
