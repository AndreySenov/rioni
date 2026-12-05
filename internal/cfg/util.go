// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package cfg

const (
	EnvRioniConfigFile                   = "RIONI_CONFIG_FILE"
	EnvRioniRelayUpstream                = "RIONI_RELAY_UPSTREAM"
	EnvRioniRelayClientTimeout           = "RIONI_RELAY_CLIENT_TIMEOUT"
	EnvRioniRelayClientReadLimit         = "RIONI_RELAY_CLIENT_READ_LIMIT"
	EnvRioniRelayClientDNS               = "RIONI_RELAY_CLIENT_DNS"
	EnvRioniRelayClientDNSTimeout        = "RIONI_RELAY_CLIENT_DNS_TIMEOUT"
	EnvRioniServerHTTPEnable             = "RIONI_SERVER_HTTP_ENABLE"
	EnvRioniServerHTTPAddress            = "RIONI_SERVER_HTTP_ADDRESS"
	EnvRioniServerHTTPReadHeaderTimeout  = "RIONI_SERVER_HTTP_READ_HEADER_TIMEOUT"
	EnvRioniServerHTTPReadTimeout        = "RIONI_SERVER_HTTP_READ_TIMEOUT"
	EnvRioniServerHTTPReadLimit          = "RIONI_SERVER_HTTP_READ_LIMIT"
	EnvRioniServerHTTPWriteTimeout       = "RIONI_SERVER_HTTP_WRITE_TIMEOUT"
	EnvRioniServerHTTPIdleTimeout        = "RIONI_SERVER_HTTP_IDLE_TIMEOUT"
	EnvRioniServerHTTPTLSCertFile        = "RIONI_SERVER_HTTP_TLS_CERT_FILE"
	EnvRioniServerHTTPTLSKeyFile         = "RIONI_SERVER_HTTP_TLS_KEY_FILE"
	EnvRioniServerHTTPTLSBuildSelfSigned = "RIONI_SERVER_HTTP_TLS_BUILD_SELF_SIGNED"
	EnvRioniServerDNSEnable              = "RIONI_SERVER_DNS_ENABLE"
	EnvRioniServerDNSAddress             = "RIONI_SERVER_DNS_ADDRESS"
	EnvRioniServerDNSReadTimeout         = "RIONI_SERVER_DNS_READ_TIMEOUT"
	EnvRioniServerDNSWriteTimeout        = "RIONI_SERVER_DNS_WRITE_TIMEOUT"
	EnvRioniLogFormat                    = "RIONI_LOG_FORMAT"
)
