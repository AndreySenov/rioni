// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package cfg

import (
	"fmt"
	"net/netip"
	"strings"
)

const defaultDNSPort = 53

func ParseAddrPort(s string, defaultPort uint16) (netip.AddrPort, error) {
	input := strings.TrimSpace(s)

	if addrPort, err := netip.ParseAddrPort(input); err == nil {
		if addrPort.Port() == 0 {
			return netip.AddrPort{}, fmt.Errorf("invalid address %q: port must not be zero", s)
		}
		return addrPort, nil
	}

	host := input
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}

	addr, err := netip.ParseAddr(host)
	if err != nil {
		return netip.AddrPort{}, fmt.Errorf("invalid address %q: expected an IP address with an optional port", s)
	}

	return netip.AddrPortFrom(addr, defaultPort), nil
}

type DNSAddr netip.AddrPort

func (a *DNSAddr) UnmarshalText(text []byte) error {
	addrPort, err := ParseAddrPort(string(text), defaultDNSPort)
	if err != nil {
		return err
	}

	*a = DNSAddr(addrPort)
	return nil
}
