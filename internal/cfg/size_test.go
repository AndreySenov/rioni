// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package cfg

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSizeUnmarshalText(t *testing.T) {
	valid := []struct {
		name     string
		input    string
		expected Size
	}{
		{"bytes", "100", 100},
		{"bytes with b suffix", "100b", 100},
		{"bytes with B suffix", "100B", 100},
		{"kilobytes lowercase", "1kb", KB},
		{"kilobytes uppercase", "1KB", KB},
		{"megabytes lowercase", "1mb", MB},
		{"megabytes uppercase", "1MB", MB},
		{"gigabytes lowercase", "1gb", GB},
		{"gigabytes uppercase", "1GB", GB},
		{"64kb from config", "64kb", 65536},
		{"1mb from config", "1mb", 1048576},
		{"spaces", " 100 kb ", 102400},
		{"zero", "0", 0},
	}

	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			var size Size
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
			var size Size
			require.Error(t, size.UnmarshalText([]byte(tt.input)))
		})
	}
}
