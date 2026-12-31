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
)

func TestChatServiceUpdateChatAcceptsNilDecisionIDAndRerankID(t *testing.T) {
	db := setupChatRESTUpdateServiceTestDB(t)
	createChatRESTUpdateServiceTestChat(t, db, "chat-1", "user-1")

	svc := NewChatService()
	ctx := serviceTestContext(t, "user-1", "user-1")
	resp, err := svc.UpdateChat(ctx, "chat-1", map[string]interface{}{
		"name":        "chat-chat-1",
		"decision_id": nil,
		"rerank_id":   nil,
		"kb_ids":      []interface{}{},
	})
	if err != nil {
		t.Fatalf("UpdateChat with nil decision_id/rerank_id and raw kb_ids failed: %v", err)
	}
	if resp["decision_id"] != (*string)(nil) && resp["decision_id"] != nil {
		t.Fatalf("expected decision_id to be nil, got %#v", resp["decision_id"])
	}
}
