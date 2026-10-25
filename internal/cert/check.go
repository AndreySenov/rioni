// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package cert

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"

	"github.com/AndreySenov/rioni/internal/cfg"
)

func Check(logger *slog.Logger, tls cfg.TLS) error {
	certMissing, err := isMissing(tls.CertFile)
	if err != nil {
		return err
	}
	keyMissing, err := isMissing(tls.KeyFile)
	if err != nil {
		return err
	}

	switch {
	case !certMissing && !keyMissing:
		return nil
	case certMissing && !keyMissing:
		return fmt.Errorf("cert file %q does not exist but key file %q exists; fix paths or delete the key file to allow generation", tls.CertFile, tls.KeyFile)
	case !certMissing && keyMissing:
		return fmt.Errorf("key file %q does not exist but cert file %q exists; fix paths or delete the cert file to allow generation", tls.KeyFile, tls.CertFile)
	case !tls.BuildSelfSigned:
		return fmt.Errorf("cert file %q and key file %q do not exist and self-signed generation is disabled", tls.CertFile, tls.KeyFile)
	}

	logger.Info("generating self-signed certificate",
		"cert_file", tls.CertFile,
		"key_file", tls.KeyFile,
	)
	if err := Build(tls); err != nil {
		return fmt.Errorf("failed to build self-signed certificate: %w", err)
	}

	return nil
}

func isMissing(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	return false, err
}
