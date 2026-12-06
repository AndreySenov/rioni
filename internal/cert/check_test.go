// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package cert_test

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"log/slog"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AndreySenov/rioni/internal/cert"
	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/stretchr/testify/require"
)

const (
	expiresSoon = "TLS certificate expires soon"
	hasExpired  = "TLS certificate has expired"
	hint        = "delete the cert and key files"
)

func TestCheckGeneratesSelfSignedCertificate(t *testing.T) {
	config := newTLSConfig(t, true)
	logger, logs := newLogger()

	require.NoError(t, cert.Check(logger, config))
	require.Contains(t, logs.String(), "generating self-signed certificate")

	certificate, err := tls.LoadX509KeyPair(config.CertFile, config.KeyFile)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now().Add(365*24*time.Hour), certificate.Leaf.NotAfter, time.Minute)

	keyInfo, err := os.Stat(config.KeyFile)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), keyInfo.Mode().Perm())
}

func TestCheckMissingFiles(t *testing.T) {
	t.Run("generation disabled", func(t *testing.T) {
		config := newTLSConfig(t, false)
		logger, _ := newLogger()

		err := cert.Check(logger, config)
		require.ErrorContains(t, err, "self-signed generation is disabled")
		require.NoFileExists(t, config.CertFile)
	})

	t.Run("only cert file exists", func(t *testing.T) {
		config := newTLSConfig(t, true)
		writeCertificate(t, config, time.Now().Add(time.Hour))
		require.NoError(t, os.Remove(config.KeyFile))
		logger, _ := newLogger()

		err := cert.Check(logger, config)
		require.ErrorContains(t, err, "key file")
		require.ErrorContains(t, err, "does not exist but cert file")
	})

	t.Run("only key file exists", func(t *testing.T) {
		config := newTLSConfig(t, true)
		writeCertificate(t, config, time.Now().Add(time.Hour))
		require.NoError(t, os.Remove(config.CertFile))
		logger, _ := newLogger()

		err := cert.Check(logger, config)
		require.ErrorContains(t, err, "cert file")
		require.ErrorContains(t, err, "does not exist but key file")
	})
}

func TestCheckExpiry(t *testing.T) {
	tests := []struct {
		name            string
		notAfter        time.Time
		buildSelfSigned bool
		contains        []string
		notContains     []string
	}{
		{
			name:            "valid",
			notAfter:        time.Now().Add(365 * 24 * time.Hour),
			buildSelfSigned: true,
			notContains:     []string{expiresSoon, hasExpired},
		},
		{
			name:            "expires soon",
			notAfter:        time.Now().Add(10 * 24 * time.Hour),
			buildSelfSigned: true,
			contains:        []string{expiresSoon, hint},
			notContains:     []string{hasExpired},
		},
		{
			name:            "expired",
			notAfter:        time.Now().Add(-time.Hour),
			buildSelfSigned: true,
			contains:        []string{hasExpired, hint},
			notContains:     []string{expiresSoon},
		},
		{
			name:            "no hint when generation is disabled",
			notAfter:        time.Now().Add(-time.Hour),
			buildSelfSigned: false,
			contains:        []string{hasExpired},
			notContains:     []string{hint},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := newTLSConfig(t, tt.buildSelfSigned)
			writeCertificate(t, config, tt.notAfter)
			logger, logs := newLogger()

			require.NoError(t, cert.Check(logger, config))
			for _, s := range tt.contains {
				require.Contains(t, logs.String(), s)
			}
			for _, s := range tt.notContains {
				require.NotContains(t, logs.String(), s)
			}
		})
	}
}

func TestCheckInvalidCertificate(t *testing.T) {
	t.Run("key does not match", func(t *testing.T) {
		config := newTLSConfig(t, true)
		writeCertificate(t, config, time.Now().Add(time.Hour))

		other := newTLSConfig(t, true)
		writeCertificate(t, other, time.Now().Add(time.Hour))
		config.KeyFile = other.KeyFile

		logger, _ := newLogger()
		require.ErrorContains(t, cert.Check(logger, config), "private key does not match public key")
	})

	t.Run("malformed cert file", func(t *testing.T) {
		config := newTLSConfig(t, true)
		writeCertificate(t, config, time.Now().Add(time.Hour))
		require.NoError(t, os.WriteFile(config.CertFile, []byte("not a certificate"), 0o644))

		logger, _ := newLogger()
		require.ErrorContains(t, cert.Check(logger, config), "failed to load TLS certificate")
	})
}

func newTLSConfig(t *testing.T, buildSelfSigned bool) cfg.TLS {
	t.Helper()

	dir := t.TempDir()
	return cfg.TLS{
		CertFile:        filepath.Join(dir, "tls", "rioni.crt"),
		KeyFile:         filepath.Join(dir, "tls", "rioni.key"),
		BuildSelfSigned: buildSelfSigned,
	}
}

func newLogger() (*slog.Logger, *bytes.Buffer) {
	logs := new(bytes.Buffer)
	return slog.New(slog.NewTextHandler(logs, nil)), logs
}

func writeCertificate(t *testing.T, config cfg.TLS, notAfter time.Time) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    notAfter.Add(-365 * 24 * time.Hour),
		NotAfter:     notAfter,
	}
	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	require.NoError(t, err)

	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)

	require.NoError(t, os.MkdirAll(filepath.Dir(config.CertFile), 0o755))
	require.NoError(t, os.WriteFile(config.CertFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}), 0o644))
	require.NoError(t, os.WriteFile(config.KeyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600))
}
