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
	"context"
	"errors"
	"slices"
	"testing"
)

// failSitemapFetch makes the connector fail for one URL.
func failSitemapFetch(connector *SitemapConnector, url string, failure error) {
	fetch := connector.fetch
	connector.fetch = func(ctx context.Context, rawURL string) ([]byte, string, error) {
		if rawURL == url {
			return nil, "", failure
		}
		return fetch(ctx, rawURL)
	}
}

func TestSitemapPruneRefusesIncompleteSnapshots(t *testing.T) {
	outage := errors.New("connection reset")
	for name, tc := range map[string]struct {
		config map[string]any
		url    string
		err    error
	}{
		"nested sitemap outage":     {map[string]any{}, "https://example.com/sitemap-pages.xml", outage},
		"nested sitemap gone":       {map[string]any{}, "https://example.com/sitemap-pages.xml", &sitemapStatusError{status: 404}},
		"page outage, pdf links":    {map[string]any{"follow_pdf_links": true}, "https://example.com/new", outage},
		"page 503, page links":      {map[string]any{"follow_page_links": true}, "https://example.com/new", &sitemapStatusError{status: 503}},
		"filter excludes all pages": {map[string]any{"url_filter": "/no-such-section/"}, "", nil},
	} {
		t.Run(name, func(t *testing.T) {
			connector := newSitemapTestConnector(t, tc.config, pruneSitemapFixture())
			if tc.url != "" {
				failSitemapFetch(connector, tc.url, tc.err)
			}
			if _, err := connector.OpenPrune(t.Context(), PruneRequest{}); err == nil {
				t.Fatal("OpenPrune returned an incomplete snapshot")
			}
		})
	}
}

func TestSitemapPruneToleratesMissingPage(t *testing.T) {
	connector := newSitemapTestConnector(t, map[string]any{"follow_pdf_links": true}, pruneSitemapFixture())
	failSitemapFetch(connector, "https://example.com/old", &sitemapStatusError{status: 404})
	ids := sitemapPruneSourceIDs(t, connector)
	for _, url := range []string{"https://example.com/old", "https://example.com/docs/guide.pdf"} {
		if !slices.Contains(ids, expectedSitemapSourceID(url)) {
			t.Errorf("snapshot lost %s: %v", url, ids)
		}
	}
}

func TestSitemapPruneWithUnfetchableDiscoveredPage(t *testing.T) {
	const linked = "https://example.com/members-only"
	open := func(t *testing.T, config map[string]any, failure error) error {
		fixture := pruneSitemapFixture()
		fixture["https://example.com/new"] = [2]string{"text/html", `<html><body><a href="/members-only">Members</a></body></html>`}
		config["follow_page_links"] = true
		connector := newSitemapTestConnector(t, config, fixture)
		failSitemapFetch(connector, linked, failure)
		_, err := connector.OpenPrune(t.Context(), PruneRequest{})
		return err
	}
	for _, failure := range []error{&sitemapStatusError{status: 401}, &sitemapStatusError{status: 403}, errSitemapFileTooLarge} {
		if err := open(t, map[string]any{}, failure); err != nil {
			t.Errorf("a permanently refused link stopped prune: %v", err)
		}
	}
	for _, failure := range []error{&sitemapStatusError{status: 503}, &sitemapStatusError{status: 429}, errors.New("connection reset")} {
		if err := open(t, map[string]any{}, failure); err == nil {
			t.Errorf("prune ignored an outage: %v", failure)
		}
	}
	// At the last level the links are not followed, so the page is not needed.
	if err := open(t, map[string]any{"max_page_depth": 1}, errors.New("connection reset")); err != nil {
		t.Errorf("prune fetched a page whose links it does not follow: %v", err)
	}
}

func TestSitemapPruneRefusesBlankLocations(t *testing.T) {
	fixture := pruneSitemapFixture()
	fixture["https://example.com/sitemap-pages.xml"] = [2]string{"application/xml", `<urlset><url><loc>https://example.com/old</loc></url><url><loc> </loc></url></urlset>`}
	if _, err := newSitemapTestConnector(t, map[string]any{}, fixture).OpenPrune(t.Context(), PruneRequest{}); err == nil {
		t.Fatal("prune accepted a sitemap with a blank location")
	}
}

func TestSitemapSyncStillSkipsBrokenNestedSitemap(t *testing.T) {
	connector := newSitemapTestConnector(t, map[string]any{}, defaultSitemapFixture())
	failSitemapFetch(connector, "https://example.com/sitemap-pages.xml", errors.New("connection reset"))
	if _, err := connector.OpenSync(t.Context(), SyncRequest{FromBeginning: true}); err != nil {
		t.Fatalf("a broken nested sitemap stopped the sync: %v", err)
	}
}

// pruneSitemapFixture is completeSitemapFixture plus the home page that its
// pages link to, so that only the failure under test can break a snapshot.
func pruneSitemapFixture() sitemapFixture {
	fixture := completeSitemapFixture()
	fixture["https://example.com/"] = [2]string{"text/html", "<html><body>Home</body></html>"}
	return fixture
}
