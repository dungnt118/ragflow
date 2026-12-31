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

package connector

import (
	"errors"
	"fmt"
	"net/http"
)

// sitemapStatusError reports the HTTP status of a rejected sitemap or page fetch.
type sitemapStatusError struct{ status int }

func (e *sitemapStatusError) Error() string {
	return fmt.Sprintf("remote URL returned HTTP %d", e.status)
}

var errSitemapFileTooLarge = fmt.Errorf("remote file exceeds the maximum allowed size of %d bytes", maxSitemapFileSize)

// sitemapPageLinksToNothing reports whether prune may treat a page it could not
// fetch as one without links. That holds for a page that no longer exists. A
// page only discovered through a link may also be permanently refused or too
// large, which must not stop prune for good; an outage always does.
func sitemapPageLinksToNothing(err error, discovered bool) bool {
	if discovered && errors.Is(err, errSitemapFileTooLarge) {
		return true
	}
	var statusErr *sitemapStatusError
	if !errors.As(err, &statusErr) {
		return false
	}
	switch status := statusErr.status; {
	case status == http.StatusNotFound || status == http.StatusGone:
		return true
	case status == http.StatusRequestTimeout || status == http.StatusTooManyRequests:
		return false
	default:
		return discovered && status >= 400 && status < 500
	}
}
