// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package cfg

import (
	"time"
)

type Config struct {
	Rioni Rioni `yaml:"rioni" envPrefix:"RIONI_"`
}

type Rioni struct {
	Relay  Relay  `yaml:"relay" envPrefix:"RELAY_"`
	Server Server `yaml:"server" envPrefix:"SERVER_"`
	Log    Log    `yaml:"log" envPrefix:"LOG_"`
}

type Relay struct {
	Upstream []string `yaml:"upstream" env:"UPSTREAM" envSeparator:","`
	Client   Client   `yaml:"client" envPrefix:"CLIENT_"`
}

type Client struct {
	Timeout    time.Duration `yaml:"timeout" env:"TIMEOUT"`
	ReadLimit  Size          `yaml:"read-limit" env:"READ_LIMIT"`
	DNS        []DNSAddr     `yaml:"dns" env:"DNS" envSeparator:","`
	DNSTimeout time.Duration `yaml:"dns-timeout" env:"DNS_TIMEOUT"`
}

type Server struct {
	HTTP HTTP `yaml:"http" envPrefix:"HTTP_"`
	DNS  DNS  `yaml:"dns" envPrefix:"DNS_"`
}

type HTTP struct {
	Enable            bool          `yaml:"enable" env:"ENABLE"`
	Address           string        `yaml:"address" env:"ADDRESS"`
	ReadHeaderTimeout time.Duration `yaml:"read-header-timeout" env:"READ_HEADER_TIMEOUT"`
	ReadTimeout       time.Duration `yaml:"read-timeout" env:"READ_TIMEOUT"`
	ReadLimit         Size          `yaml:"read-limit" env:"READ_LIMIT"`
	WriteTimeout      time.Duration `yaml:"write-timeout" env:"WRITE_TIMEOUT"`
	IdleTimeout       time.Duration `yaml:"idle-timeout" env:"IDLE_TIMEOUT"`
	TLS               TLS           `yaml:"tls" envPrefix:"TLS_"`
}

type TLS struct {
	CertFile        string `yaml:"cert-file" env:"CERT_FILE"`
	KeyFile         string `yaml:"key-file" env:"KEY_FILE"`
	BuildSelfSigned bool   `yaml:"build-self-signed" env:"BUILD_SELF_SIGNED"`
}

type DNS struct {
	Enable       bool          `yaml:"enable" env:"ENABLE"`
	Address      string        `yaml:"address" env:"ADDRESS"`
	ReadTimeout  time.Duration `yaml:"read-timeout" env:"READ_TIMEOUT"`
	WriteTimeout time.Duration `yaml:"write-timeout" env:"WRITE_TIMEOUT"`
}

type Log struct {
	Format string `yaml:"format" env:"FORMAT"`
}

func Default() Config {
	return Config{
		Rioni: Rioni{
			Relay: Relay{
				Client: Client{
					Timeout:    5 * time.Second,
					ReadLimit:  1 * MB,
					DNSTimeout: 1 * time.Second,
				},
			},
			Server: Server{
				HTTP: HTTP{
					Enable:            true,
					Address:           ":443",
					ReadHeaderTimeout: 5 * time.Second,
					ReadTimeout:       10 * time.Second,
					ReadLimit:         64 * KB,
					WriteTimeout:      10 * time.Second,
					IdleTimeout:       30 * time.Second,
					TLS: TLS{
						BuildSelfSigned: true,
					},
				},
				DNS: DNS{
					Enable:       true,
					Address:      ":53",
					ReadTimeout:  2 * time.Second,
					WriteTimeout: 2 * time.Second,
				},
			},
			Log: Log{
				Format: "text",
			},
		},
	}
}
