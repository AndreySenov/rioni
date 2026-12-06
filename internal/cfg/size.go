// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package cfg

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Size int64

const (
	Byte Size = 1
	KB        = 1 << 10 * Byte
	MB        = 1 << 20 * Byte
	GB        = 1 << 30 * Byte
)

func (s *Size) UnmarshalText(text []byte) error {
	input := strings.ReplaceAll(strings.ToLower(string(text)), " ", "")

	number, unit := input, Byte
	for _, suffix := range []struct {
		text string
		unit Size
	}{
		{"kb", KB},
		{"mb", MB},
		{"gb", GB},
		{"b", Byte},
	} {
		if trimmed, ok := strings.CutSuffix(input, suffix.text); ok {
			number, unit = trimmed, suffix.unit
			break
		}
	}

	value, err := strconv.ParseInt(number, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid size %q: expected a number with an optional b, kb, mb or gb suffix", text)
	}
	if value > math.MaxInt64/int64(unit) || value < math.MinInt64/int64(unit) {
		return fmt.Errorf("invalid size %q: out of range", text)
	}

	*s = Size(value) * unit
	return nil
}
