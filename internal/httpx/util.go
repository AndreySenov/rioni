// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package httpx

import (
	"mime"
	"net/http"
)

const (
	ContentTypeApplicationDNSMessage = "application/dns-message"
	HeaderAccept                     = "Accept"
	HeaderAllow                      = "Allow"
	HeaderContentType                = "Content-Type"
)

func IsStatusOK(response *http.Response) bool {
	return response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices
}

func IsStatusNotOK(response *http.Response) bool {
	return !IsStatusOK(response)
}

func GetResponseContentType(response *http.Response) (mediatype string, params map[string]string, err error) {
	return mime.ParseMediaType(response.Header.Get(HeaderContentType))
}

func GetRequestAttrs(request *http.Request) []any {
	return []any{
		"method", request.Method,
		"host", request.Host,
		"remote_addr", request.RemoteAddr,
		"user_agent", request.UserAgent(),
	}
}
