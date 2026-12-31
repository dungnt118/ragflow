//
//  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.
//

package gateway

import (
	"net/http"
	"net/url"
	"strings"
)

// HeaderWidgetParentOrigin carries the embedding page's origin on same-origin
// calls made by a RAGFlow widget/share iframe.
const HeaderWidgetParentOrigin = "X-Widget-Parent-Origin"

var widgetPagePaths = map[string]bool{
	"/chats/widget": true,
	"/chats/share":  true,
	"/chat/share":   true,
	"/agent/share":  true,
}

// WidgetFrameParentOrigin returns the declared parent origin of a request made
// by one of RAGFlow's own widget/share pages, or "" when the header is absent or
// the request cannot be attributed to such a page. The caller must still check
// the returned value against the allowlist.
func WidgetFrameParentOrigin(r *http.Request) string {
	parent := strings.TrimSpace(r.Header.Get(HeaderWidgetParentOrigin))
	if parent == "" {
		return ""
	}
	// Browser-set and not forgeable by page scripts.
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		return ""
	}
	referer, err := url.Parse(strings.TrimSpace(r.Header.Get("Referer")))
	if err != nil || !widgetPagePaths[strings.TrimSuffix(referer.Path, "/")] || !isRequestHost(r, referer) {
		return ""
	}
	if raw := strings.TrimSpace(r.Header.Get("Origin")); raw != "" {
		origin, err := url.Parse(raw)
		if err != nil || !isRequestHost(r, origin) {
			return ""
		}
	}
	return parent
}

// isRequestHost reports whether u points at the host this request was sent to,
// either directly (Host) or through a reverse proxy (X-Forwarded-Host).
func isRequestHost(r *http.Request, u *url.URL) bool {
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return false
	}
	defaultPort := ":80"
	if u.Scheme == "https" {
		defaultPort = ":443"
	}
	want := strings.TrimSuffix(strings.ToLower(u.Host), defaultPort)
	forwarded, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Host"), ",")
	for _, host := range []string{r.Host, forwarded} {
		if strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), defaultPort) == want {
			return true
		}
	}
	return false
}
