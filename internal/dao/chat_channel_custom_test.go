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

package dao

import (
	"testing"

	"ragflow/internal/entity"
)

func TestChatChannelDAO_ListByIDsJoinsUserCanvasTitle(t *testing.T) {
	db := setupChatChannelTestDB(t)
	pushDB(t, db)
	dao := NewChatChannel()

	agentTitle := "Agent QLTN"
	uc := &entity.UserCanvas{
		ID:             "agent-1",
		UserID:         "tenant-1",
		Title:          &agentTitle,
		CanvasCategory: "agent_canvas",
		DSL:            entity.JSONMap{},
	}
	if err := db.Create(uc).Error; err != nil {
		t.Fatalf("failed to create test user canvas: %v", err)
	}

	cc := &entity.ChatChannel{
		ID:       "chan-agent-1",
		TenantID: "tenant-1",
		Name:     "Thần Nông FAQ-Bot",
		Channel:  "telegram",
		Config:   entity.JSONMap{"bot_token": "tg-token"},
		AgentID:  &uc.ID,
		Status:   1,
	}
	if err := db.Create(cc).Error; err != nil {
		t.Fatalf("failed to create chat channel: %v", err)
	}

	list, err := dao.ListByIDs(t.Context(), db, []string{"chan-agent-1"})
	if err != nil {
		t.Fatalf("ListByIDs failed: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 item, got %d", len(list))
	}
	if list[0].AgentID == nil || *list[0].AgentID != "agent-1" {
		t.Fatalf("expected agent_id %q, got %v", "agent-1", list[0].AgentID)
	}
	if list[0].AgentName == nil || *list[0].AgentName != "Agent QLTN" {
		t.Fatalf("expected agent_name %q, got %v", "Agent QLTN", list[0].AgentName)
	}
	if list[0].ChatID != nil || list[0].DialogName != nil {
		t.Fatalf("expected nil chat_id and dialog_name when bound to agent, got chat_id=%v dialog_name=%v", list[0].ChatID, list[0].DialogName)
	}
}
