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

package models

import (
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/cloudwego/eino/schema"
)

// TestFailoverChainStopsOnInvalidRequestAndConfigured4xx verifies that schema/
// configuration 400 invalid_request_error ALWAYS stops failover (never falls
// through to a stub backup), and that SetStopOnRequestRejected(true) stops on
// all client 4xx rejections while still failing over on 429 and 503.
func TestFailoverChainStopsOnInvalidRequestAndConfigured4xx(t *testing.T) {
	invalidBody := `{"error":{"message":"Invalid 'tools[1].function.name'","type":"invalid_request_error","code":"invalid_value"}}`
	for _, tc := range []struct {
		name           string
		stopOn4xx      bool
		err            error
		wantBackupCall int
		wantErr        bool
	}{
		{"invalid_request_error stops by default", false, &APIStatusError{Status: http.StatusBadRequest, Body: invalidBody}, 0, true},
		{"invalid_request_error stops when flag enabled", true, &APIStatusError{Status: http.StatusBadRequest, Body: invalidBody}, 0, true},
		{"generic 400 stops when flag enabled", true, &APIStatusError{Status: http.StatusBadRequest, Body: "bad request"}, 0, true},
		{"429 still fails over when flag enabled", true, &APIStatusError{Status: http.StatusTooManyRequests, Body: "rate limit"}, 1, false},
		{"503 still fails over when flag enabled", true, &APIStatusError{Status: http.StatusServiceUnavailable, Body: "down"}, 1, false},
	} {
		for _, streaming := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/stream=%v", tc.name, streaming), func(t *testing.T) {
				primary := &failoverFlipDriver{invoke: func() error { return tc.err }}
				backup := &failoverFlipDriver{}
				m, err := NewFailoverEinoChatModelWithFlip([]*ChatModel{
					{ModelDriver: primary, ModelName: ptr("primary"), ModelID: "member-a"},
					{ModelDriver: backup, ModelName: ptr("stub-backup"), ModelID: "member-b"},
				}, nil, nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				m.SetStopOnRequestRejected(tc.stopOn4xx)
				// Ensure flag survives WithTools and WithToolChoice copies.
				bound, bErr := m.WithTools([]*schema.ToolInfo{{Name: "mcp_guide_overview_0"}})
				if bErr != nil {
					t.Fatal(bErr)
				}
				derived := bound.(*EinoChatModel).WithToolChoice("auto")

				var gotErr error
				msgs := []*schema.Message{schema.UserMessage("hi")}
				if streaming {
					sr, serr := derived.Stream(t.Context(), msgs)
					if serr != nil {
						gotErr = serr
					} else {
						defer sr.Close()
						for {
							if _, rErr := sr.Recv(); rErr == io.EOF {
								break
							} else if rErr != nil {
								gotErr = rErr
								break
							}
						}
					}
				} else {
					_, gotErr = derived.Generate(t.Context(), msgs)
				}
				if tc.wantErr && gotErr == nil {
					t.Fatalf("expected error, got nil")
				}
				if !tc.wantErr && gotErr != nil {
					t.Fatalf("expected failover success, got error: %v", gotErr)
				}
				if primary.calls != 1 {
					t.Fatalf("primary calls = %d, want 1", primary.calls)
				}
				if backup.calls != tc.wantBackupCall {
					t.Fatalf("backup calls = %d, want %d", backup.calls, tc.wantBackupCall)
				}
			})
		}
	}
}
