// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package cfg

import (
	"errors"
	"fmt"
	"time"
)

func Check(config Config) error {
	relayConfig := config.Rioni.Relay
	if len(relayConfig.Upstream) == 0 {
		return errors.New("relay configuration error: at least one upstream DNS-over-HTTPS server must be configured")
	}
	if len(relayConfig.Client.DNS) == 0 {
		return errors.New("relay client configuration error: at least one DNS server must be configured to resolve upstream domains")
	}
	if err := checkPositive("relay client",
		namedTimeout{"timeout", relayConfig.Client.Timeout},
		namedTimeout{"dns-timeout", relayConfig.Client.DNSTimeout},
	); err != nil {
		return err
	}
	if relayConfig.Client.ReadLimit <= 0 {
		return fmt.Errorf("relay client configuration error: read-limit must be positive, got %d", relayConfig.Client.ReadLimit)
	}

	httpConfig := config.Rioni.Server.HTTP
	if httpConfig.Enable {
		if httpConfig.Address == "" {
			return errors.New("DNS-over-HTTPS server configuration error: listen address must be specified")
		}
		if httpConfig.ReadLimit <= 0 {
			return fmt.Errorf("DNS-over-HTTPS server configuration error: read-limit must be positive, got %d", httpConfig.ReadLimit)
		}
		if err := checkPositive("DNS-over-HTTPS server",
			namedTimeout{"read-header-timeout", httpConfig.ReadHeaderTimeout},
			namedTimeout{"read-timeout", httpConfig.ReadTimeout},
			namedTimeout{"write-timeout", httpConfig.WriteTimeout},
			namedTimeout{"idle-timeout", httpConfig.IdleTimeout},
		); err != nil {
			return err
		}
		if httpConfig.TLS.CertFile == "" {
			return errors.New("DNS-over-HTTPS server TLS configuration error: certificate file path must be specified")
		}
		if httpConfig.TLS.KeyFile == "" {
			return errors.New("DNS-over-HTTPS server TLS configuration error: private key file path must be specified")
		}
	}

	dnsConfig := config.Rioni.Server.DNS
	if dnsConfig.Enable {
		if dnsConfig.Address == "" {
			return errors.New("DNS server configuration error: listen address must be specified")
		}
		if err := checkPositive("DNS server",
			namedTimeout{"read-timeout", dnsConfig.ReadTimeout},
			namedTimeout{"write-timeout", dnsConfig.WriteTimeout},
		); err != nil {
			return err
		}
	}

	logConfig := config.Rioni.Log
	if logConfig.Format != "" && logConfig.Format != "json" && logConfig.Format != "text" {
		return fmt.Errorf("log configuration error: unsupported log format %s, specify %s or %s", logConfig.Format, "json", "text")
	}

	return nil
}

type namedTimeout struct {
	name  string
	value time.Duration
}

func checkPositive(component string, timeouts ...namedTimeout) error {
	for _, timeout := range timeouts {
		if timeout.value <= 0 {
			return fmt.Errorf("%s configuration error: %s must be positive, got %s", component, timeout.name, timeout.value)
		}
	}
	return nil
}
