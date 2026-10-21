// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package cfg

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestReadEnv(t *testing.T) {
	t.Run("empty env", func(t *testing.T) {
		cfg, err := ReadEnv()
		require.NoError(t, err)
		require.Equal(t, Default(), cfg)
	})

	t.Run("non-empty env", func(t *testing.T) {
		t.Setenv(EnvRioniRelayUpstream, "https://upstream-1.example,https://upstream-2.example")
		t.Setenv(EnvRioniRelayClientDNS, "1.1.1.1:53,8.8.8.8:53")
		t.Setenv(EnvRioniRelayClientTimeout, "7s")
		t.Setenv(EnvRioniRelayClientReadLimit, "2mb")

		t.Setenv(EnvRioniServerHTTPEnable, "false")
		t.Setenv(EnvRioniServerHTTPAddress, "127.0.0.1:8443")
		t.Setenv(EnvRioniServerHTTPReadHeaderTimeout, "6s")
		t.Setenv(EnvRioniServerHTTPReadTimeout, "11s")
		t.Setenv(EnvRioniServerHTTPReadLimit, "96kb")
		t.Setenv(EnvRioniServerHTTPWriteTimeout, "12s")
		t.Setenv(EnvRioniServerHTTPIdleTimeout, "33s")
		t.Setenv(EnvRioniServerHTTPTLSCertFile, "/tmp/cert.pem")
		t.Setenv(EnvRioniServerHTTPTLSKeyFile, "/tmp/key.pem")
		t.Setenv(EnvRioniServerHTTPTLSBuildSelfSigned, "false")

		t.Setenv(EnvRioniServerDNSEnable, "false")
		t.Setenv(EnvRioniServerDNSAddress, "127.0.0.1:1053")
		t.Setenv(EnvRioniServerDNSReadTimeout, "3s")
		t.Setenv(EnvRioniServerDNSWriteTimeout, "4s")
		t.Setenv(EnvRioniLogFormat, "json")

		cfg, err := ReadEnv()
		require.NoError(t, err)

		relay := cfg.Rioni.Relay
		require.Equal(t, []string{"https://upstream-1.example", "https://upstream-2.example"}, relay.Upstream)
		require.Equal(t, []string{"1.1.1.1:53", "8.8.8.8:53"}, relay.Client.DNS)
		require.Equal(t, 7*time.Second, relay.Client.Timeout)
		require.Equal(t, 2*MB, relay.Client.ReadLimit)

		http := cfg.Rioni.Server.HTTP
		require.False(t, http.Enable)
		require.Equal(t, "127.0.0.1:8443", http.Address)
		require.Equal(t, 6*time.Second, http.ReadHeaderTimeout)
		require.Equal(t, 11*time.Second, http.ReadTimeout)
		require.Equal(t, 96*KB, http.ReadLimit)
		require.Equal(t, 12*time.Second, http.WriteTimeout)
		require.Equal(t, 33*time.Second, http.IdleTimeout)
		require.Equal(t, "/tmp/cert.pem", http.TLS.CertFile)
		require.Equal(t, "/tmp/key.pem", http.TLS.KeyFile)
		require.False(t, http.TLS.BuildSelfSigned)

		dns := cfg.Rioni.Server.DNS
		require.False(t, dns.Enable)
		require.Equal(t, "127.0.0.1:1053", dns.Address)
		require.Equal(t, 3*time.Second, dns.ReadTimeout)
		require.Equal(t, 4*time.Second, dns.WriteTimeout)

		require.Equal(t, "json", cfg.Rioni.Log.Format)
	})

	t.Run("empty variable is ignored", func(t *testing.T) {
		t.Setenv(EnvRioniServerDNSAddress, "")

		cfg, err := ReadEnv()
		require.NoError(t, err)
		require.Equal(t, ":53", cfg.Rioni.Server.DNS.Address)
	})

	t.Run("invalid values", func(t *testing.T) {
		for name, value := range map[string]string{
			EnvRioniRelayClientTimeout:   "5x",
			EnvRioniRelayClientReadLimit: "64k",
			EnvRioniServerHTTPEnable:     "ture",
		} {
			t.Run(name, func(t *testing.T) {
				t.Setenv(name, value)

				_, err := ReadEnv()
				require.ErrorContains(t, err, value)
			})
		}
	})
}

func TestReadEnvToTarget(t *testing.T) {
	cfg, err := ReadFile("../../configs/rioni.cfg.yml")
	require.NoError(t, err)

	t.Setenv(EnvRioniRelayUpstream, "https://upstream-env.example")
	t.Setenv(EnvRioniRelayClientTimeout, "8s")
	t.Setenv(EnvRioniRelayClientReadLimit, "3mb")
	t.Setenv(EnvRioniServerHTTPEnable, "false")
	t.Setenv(EnvRioniServerHTTPAddress, "127.0.0.1:9443")
	t.Setenv(EnvRioniServerHTTPReadHeaderTimeout, "7s")
	t.Setenv(EnvRioniServerHTTPReadTimeout, "15s")
	t.Setenv(EnvRioniServerHTTPReadLimit, "128kb")
	t.Setenv(EnvRioniServerHTTPWriteTimeout, "13s")
	t.Setenv(EnvRioniServerHTTPIdleTimeout, "35s")
	t.Setenv(EnvRioniServerHTTPTLSBuildSelfSigned, "false")
	t.Setenv(EnvRioniServerDNSEnable, "false")
	t.Setenv(EnvRioniServerDNSAddress, "127.0.0.1:2053")
	t.Setenv(EnvRioniServerDNSReadTimeout, "5s")
	t.Setenv(EnvRioniServerDNSWriteTimeout, "6s")
	t.Setenv(EnvRioniLogFormat, "json")

	cfg, err = ReadEnvToTarget(cfg)
	require.NoError(t, err)

	relay := cfg.Rioni.Relay
	require.Equal(t, []string{"https://upstream-env.example"}, relay.Upstream)
	require.Equal(t, 8*time.Second, relay.Client.Timeout)
	require.Equal(t, 3*MB, relay.Client.ReadLimit)
	require.Equal(t, []string{"8.8.8.8", "1.1.1.1"}, relay.Client.DNS, "not set in env, file value kept")

	http := cfg.Rioni.Server.HTTP
	require.False(t, http.Enable)
	require.Equal(t, "127.0.0.1:9443", http.Address)
	require.Equal(t, 7*time.Second, http.ReadHeaderTimeout)
	require.Equal(t, 15*time.Second, http.ReadTimeout)
	require.Equal(t, 128*KB, http.ReadLimit)
	require.Equal(t, 13*time.Second, http.WriteTimeout)
	require.Equal(t, 35*time.Second, http.IdleTimeout)
	require.Equal(t, "tls/rioni.crt", http.TLS.CertFile, "not set in env, file value kept")
	require.Equal(t, "tls/rioni.key", http.TLS.KeyFile, "not set in env, file value kept")
	require.False(t, http.TLS.BuildSelfSigned)

	dns := cfg.Rioni.Server.DNS
	require.False(t, dns.Enable)
	require.Equal(t, "127.0.0.1:2053", dns.Address)
	require.Equal(t, 5*time.Second, dns.ReadTimeout)
	require.Equal(t, 6*time.Second, dns.WriteTimeout)

	require.Equal(t, "json", cfg.Rioni.Log.Format)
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

	cfg, err := ReadFile(path)
	require.NoError(t, err)

	cfg, err = ReadEnvToTarget(cfg)
	require.NoError(t, err)

	relay := cfg.Rioni.Relay
	require.Equal(t, []string{"https://upstream-file.example"}, relay.Upstream)
	require.Equal(t, 9*time.Second, relay.Client.Timeout)
	require.Equal(t, 2*MB, relay.Client.ReadLimit)
	require.Equal(t, []string{"9.9.9.9"}, relay.Client.DNS)

	http := cfg.Rioni.Server.HTTP
	require.False(t, http.Enable)
	require.Equal(t, "127.0.0.1:18444", http.Address)
	require.Equal(t, 3*time.Second, http.ReadHeaderTimeout)
	require.Equal(t, 4*time.Second, http.ReadTimeout)
	require.Equal(t, 32*KB, http.ReadLimit)
	require.Equal(t, 6*time.Second, http.WriteTimeout)
	require.Equal(t, 30*time.Second, http.IdleTimeout, "missing in file, default expected")
	require.Equal(t, "tls/file.crt", http.TLS.CertFile)
	require.Equal(t, "tls/file.key", http.TLS.KeyFile)
	require.False(t, http.TLS.BuildSelfSigned)

	dns := cfg.Rioni.Server.DNS
	require.False(t, dns.Enable)
	require.Equal(t, "127.0.0.1:15400", dns.Address)
	require.Equal(t, time.Second, dns.ReadTimeout)
	require.Equal(t, 2*time.Second, dns.WriteTimeout, "missing in file, default expected")

	require.Equal(t, "json", cfg.Rioni.Log.Format)
}

func TestReadEnvToTargetMixesFileEnvAndDefaults(t *testing.T) {
	path := writeConfigFile(t, `
rioni:
  server:
    dns:
      address: 127.0.0.1:15400
      read-timeout: 1s
`)
	t.Setenv(EnvRioniServerDNSAddress, "127.0.0.1:2053")

	cfg, err := ReadFile(path)
	require.NoError(t, err)

	cfg, err = ReadEnvToTarget(cfg)
	require.NoError(t, err)

	dns := cfg.Rioni.Server.DNS
	require.Equal(t, "127.0.0.1:2053", dns.Address, "environment overrides file")
	require.Equal(t, time.Second, dns.ReadTimeout, "file value kept")
	require.Equal(t, 2*time.Second, dns.WriteTimeout, "default for missing value")
	require.True(t, dns.Enable, "default for missing value")
}

func TestReadFile(t *testing.T) {
	t.Run("file exists", func(t *testing.T) {
		cfg, err := ReadFile("../../configs/rioni.cfg.yml")
		require.NoError(t, err)

		expected := Default()
		expected.Rioni.Relay.Upstream = []string{"https://dns.google/dns-query", "https://cloudflare-dns.com/dns-query"}
		expected.Rioni.Relay.Client.DNS = []string{"8.8.8.8", "1.1.1.1"}
		expected.Rioni.Server.HTTP.TLS.CertFile = "tls/rioni.crt"
		expected.Rioni.Server.HTTP.TLS.KeyFile = "tls/rioni.key"
		require.Equal(t, expected, cfg)
	})

	t.Run("invalid values", func(t *testing.T) {
		for name, content := range map[string]string{
			"duration": "rioni: {relay: {client: {timeout: 5x}}}",
			"size":     "rioni: {server: {http: {read-limit: 64k}}}",
			"bool":     "rioni: {server: {dns: {enable: ture}}}",
		} {
			t.Run(name, func(t *testing.T) {
				_, err := ReadFile(writeConfigFile(t, content))
				require.Error(t, err)
			})
		}
	})

	t.Run("file does not exist", func(t *testing.T) {
		cfg, err := ReadFile("non-existent.yaml")
		require.Error(t, err)
		require.ErrorIs(t, err, os.ErrNotExist)
		require.Zero(t, cfg)
	})
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "rioni.cfg.yml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}
