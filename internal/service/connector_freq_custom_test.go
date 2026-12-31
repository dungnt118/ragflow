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

package service

import (
	"testing"

	"ragflow/internal/entity"
)

func TestCreateConnectorDefaultFreq(t *testing.T) {
	setupFreqValidationConnector(t)
	svc := NewConnectorService()

	tests := []struct {
		source      string
		wantRefresh int64
	}{
		{source: "web_crawler", wantRefresh: 360},
		{source: "sitemap", wantRefresh: 360},
		{source: "rss", wantRefresh: 5},
	}

	for _, tc := range tests {
		conn, err := svc.CreateConnector(serviceTestContext(t, "user-1", "user-1"), &CreateConnectorRequest{
			Name:   "test-" + tc.source,
			Source: tc.source,
			Config: entity.JSONMap{},
		})
		if err != nil {
			t.Fatalf("CreateConnector(%s) failed: %v", tc.source, err)
		}
		if conn.RefreshFreq != tc.wantRefresh {
			t.Errorf("CreateConnector(%s).RefreshFreq = %d, want %d", tc.source, conn.RefreshFreq, tc.wantRefresh)
		}
	}
}
