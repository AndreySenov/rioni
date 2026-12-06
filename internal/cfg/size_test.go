// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package cfg_test

import (
	"testing"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/stretchr/testify/require"
)

func TestSizeUnmarshalText(t *testing.T) {
	valid := []struct {
		name     string
		input    string
		expected cfg.Size
	}{
		{"bytes", "100", 100},
		{"bytes with b suffix", "100b", 100},
		{"bytes with B suffix", "100B", 100},
		{"kilobytes lowercase", "1kb", cfg.KB},
		{"kilobytes uppercase", "1KB", cfg.KB},
		{"megabytes lowercase", "1mb", cfg.MB},
		{"megabytes uppercase", "1MB", cfg.MB},
		{"gigabytes lowercase", "1gb", cfg.GB},
		{"gigabytes uppercase", "1GB", cfg.GB},
		{"64kb from config", "64kb", 65536},
		{"1mb from config", "1mb", 1048576},
		{"spaces", " 100 kb ", 102400},
		{"zero", "0", 0},
	}

	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			var size cfg.Size
			require.NoError(t, size.UnmarshalText([]byte(tt.input)))
			require.Equal(t, tt.expected, size)
		})
	}

	invalid := []struct {
		name  string
		input string
	}{
		{"empty string", ""},
		{"invalid format", "invalid"},
		{"unit without b", "64k"},
		{"unit only", "kb"},
		{"fraction", "1.5mb"},
		{"overflow", "9999999999gb"},
	}

	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			var size cfg.Size
			require.Error(t, size.UnmarshalText([]byte(tt.input)))
		})
	}
}
