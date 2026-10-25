// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package httpx

import (
	"mime"
	"net/http"
	"strconv"
	"strings"
)

const (
	ContentTypeApplicationDNSMessage = "application/dns-message"
	HeaderAccept                     = "Accept"
	HeaderContentType                = "Content-Type"
)

func IsStatusOK(response *http.Response) bool {
	return response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices
}

func IsStatusNotOK(response *http.Response) bool {
	return !IsStatusOK(response)
}

func GetResponseContentType(response *http.Response) (mediaType string, params map[string]string, err error) {
	return mime.ParseMediaType(response.Header.Get(HeaderContentType))
}

func GetRequestContentType(request *http.Request) (mediaType string, params map[string]string, err error) {
	return mime.ParseMediaType(request.Header.Get(HeaderContentType))
}

func AcceptsMediaType(request *http.Request, mediaType string) bool {
	typeWildcard, _, _ := strings.Cut(mediaType, "/")
	typeWildcard += "/*"

	var hasRanges, explicit, wildcard bool
	for _, value := range request.Header.Values(HeaderAccept) {
		for mediaRange := range strings.SplitSeq(value, ",") {
			mediaRange = strings.TrimSpace(mediaRange)
			if mediaRange == "" {
				continue
			}

			rangeType, params, err := mime.ParseMediaType(mediaRange)
			if err != nil {
				continue
			}
			hasRanges = true

			accepted := true
			if q, ok := params["q"]; ok {
				weight, err := strconv.ParseFloat(q, 64)
				accepted = err == nil && weight > 0
			}

			switch rangeType {
			case mediaType:
				if !accepted {
					return false
				}
				explicit = true
			case typeWildcard, "*/*":
				wildcard = wildcard || accepted
			}
		}
	}

	return !hasRanges || explicit || wildcard
}

func GetRequestAttrs(request *http.Request) []any {
	return []any{
		"method", request.Method,
		"host", request.Host,
		"remote_addr", request.RemoteAddr,
		"user_agent", request.UserAgent(),
	}
}
