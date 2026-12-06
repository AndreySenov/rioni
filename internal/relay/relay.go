// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package relay

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/miekg/dns"
)

type Relay struct {
	client   *Client
	upstream []string
	timeout  time.Duration
}

type queryResult struct {
	endpoint string
	response *dns.Msg
	err      error
}

func NewRelay(config cfg.Rioni) *Relay {
	return &Relay{
		client:   NewClient(config),
		upstream: slices.Clone(config.Relay.Upstream),
		timeout:  config.Relay.Client.Timeout,
	}
}

func (r *Relay) Exchange(ctx context.Context, query *dns.Msg) (*dns.Msg, error) {
	if len(r.upstream) == 0 {
		return nil, errors.New("no upstream configured")
	}
	if query.Response {
		return nil, errors.New("query is a response")
	}

	dnsMessage, err := query.Pack()
	if err != nil {
		return nil, fmt.Errorf("failed to pack query: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	results := make(chan queryResult, len(r.upstream))
	for _, endpoint := range r.upstream {
		go func() {
			response, err := r.exchangeWith(ctx, endpoint, dnsMessage, query.Id)
			results <- queryResult{endpoint: endpoint, response: response, err: err}
		}()
	}

	var errs []error
	for range len(r.upstream) {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("exchange canceled: %w", ctx.Err())
		case res := <-results:
			if res.err == nil {
				return res.response, nil
			}
			errs = append(errs, fmt.Errorf("error querying upstream %s: %w", res.endpoint, res.err))
		}
	}

	return nil, fmt.Errorf("upstream queries failed: %w", errors.Join(errs...))
}

func (r *Relay) exchangeWith(ctx context.Context, endpoint string, dnsMessage []byte, id uint16) (*dns.Msg, error) {
	body, err := r.client.Query(ctx, endpoint, dnsMessage)
	if err != nil {
		return nil, err
	}

	response := new(dns.Msg)
	if err := response.Unpack(body); err != nil {
		return nil, err
	}
	if !response.Response {
		return nil, errors.New("upstream returned query instead of answer")
	}
	if response.Id != id {
		return nil, errors.New("upstream answer id mismatch")
	}
	if response.Rcode == dns.RcodeServerFailure || response.Rcode == dns.RcodeRefused {
		return nil, fmt.Errorf("upstream answered %s", dns.RcodeToString[response.Rcode])
	}

	return response, nil
}
