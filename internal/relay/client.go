// Copyright (c) The Rioni Authors
// SPDX-License-Identifier: Apache-2.0

package relay

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/httpx"
)

type Client struct {
	readLimit int64
	http      *http.Client
}

func NewClient(config cfg.Rioni) *Client {
	return &Client{
		readLimit: int64(config.Relay.Client.ReadLimit),
		http: &http.Client{
			Transport: NewTransport(config.Relay.Client),
			Timeout:   config.Relay.Client.Timeout,
		},
	}
}

func (c *Client) Query(ctx context.Context, endpoint string, dnsMessage []byte) ([]byte, error) {
	if len(dnsMessage) == 0 {
		return nil, errors.New("dns message is empty")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(dnsMessage))
	if err != nil {
		return nil, fmt.Errorf("error creating upstream request: %w", err)
	}

	req.Header.Set(httpx.HeaderContentType, httpx.ContentTypeApplicationDNSMessage)
	req.Header.Set(httpx.HeaderAccept, httpx.ContentTypeApplicationDNSMessage)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending upstream request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if httpx.IsStatusNotOK(resp) {
		return nil, fmt.Errorf("unexpected upstream response status code: %d", resp.StatusCode)
	}

	contentType, _, err := httpx.GetResponseContentType(resp)
	if err != nil {
		return nil, fmt.Errorf("error parsing upstream response content type: %w", err)
	}
	if contentType != httpx.ContentTypeApplicationDNSMessage {
		return nil, fmt.Errorf("unexpected upstream response content type: %s", contentType)
	}

	if resp.ContentLength > c.readLimit {
		return nil, fmt.Errorf("upstream response body size %d exceeds read limit %d", resp.ContentLength, c.readLimit)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, c.readLimit+1))
	if err != nil {
		return nil, fmt.Errorf("error reading upstream response body: %w", err)
	}
	if int64(len(body)) > c.readLimit {
		return nil, fmt.Errorf("upstream response body exceeds read limit %d", c.readLimit)
	}
	if len(body) == 0 {
		return nil, errors.New("upstream response body is empty")
	}

	return body, nil
}
