// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package httpx_test

import (
	"net/http/httptest"
	"testing"

	"github.com/AndreySenov/rioni/internal/httpx"
	"github.com/stretchr/testify/require"
)

func TestAcceptsMediaType(t *testing.T) {
	tests := []struct {
		name     string
		accept   []string
		expected bool
	}{
		{"no header", nil, true},
		{"empty header", []string{""}, true},
		{"exact type", []string{"application/dns-message"}, true},
		{"any type", []string{"*/*"}, true},
		{"any application type", []string{"application/*"}, true},
		{"list with exact type", []string{"text/html, application/dns-message"}, true},
		{"list with any type", []string{"application/dns-message, */*"}, true},
		{"several header lines", []string{"text/html", "application/dns-message"}, true},
		{"parameters and spaces", []string{" application/dns-message ; q=0.5 "}, true},
		{"case insensitive", []string{"Application/DNS-Message"}, true},
		{"other type only", []string{"text/html"}, false},
		{"other application type", []string{"application/json"}, false},
		{"other type wildcard", []string{"text/*"}, false},
		{"exact type refused", []string{"application/dns-message;q=0"}, false},
		{"exact type refused despite wildcard", []string{"application/dns-message;q=0, */*"}, false},
		{"wildcard refused", []string{"*/*;q=0"}, false},
		{"invalid weight", []string{"application/dns-message;q=x"}, false},
		{"only malformed ranges", []string{";;;"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/dns-query", nil)
			for _, value := range tt.accept {
				request.Header.Add(httpx.HeaderAccept, value)
			}

			require.Equal(t, tt.expected, httpx.AcceptsMediaType(request, httpx.ContentTypeApplicationDNSMessage))
		})
	}
}
