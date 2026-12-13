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

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"ragflow/internal/entity"
)

func TestGetOwnerByTenantIDFallsBackToTenantIDUserID(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&entity.UserTenant{}); err != nil {
		t.Fatalf("migrate user_tenant: %v", err)
	}

	status := entity.TenantMembershipStatusJoined
	if err := db.Create(&entity.UserTenant{
		ID: "owner-link", UserID: "tenant-1", TenantID: "tenant-1", Status: &status,
		LLMID: "owner-default@provider",
	}).Error; err != nil {
		t.Fatalf("create owner membership: %v", err)
	}

	membership, err := NewUserTenantDAO().GetOwnerByTenantID(t.Context(), db, "tenant-1")
	if err != nil {
		t.Fatalf("GetOwnerByTenantID() error = %v", err)
	}
	if membership.UserID != "tenant-1" || membership.LLMID != "owner-default@provider" {
		t.Fatalf("GetOwnerByTenantID() = %#v, want the tenant_id=user_id membership", membership)
	}
}

func TestGetTenantsByUserIDIncludesJoinedAndInvitedOnly(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&entity.User{}, &entity.UserTenant{}); err != nil {
		t.Fatalf("migrate tables: %v", err)
	}
	for _, u := range []entity.User{
		{ID: "u-invitee", Email: "invitee@example.com", Nickname: "Invitee"},
		{ID: "t-joined", Email: "joined@example.com", Nickname: "JoinedOwner"},
		{ID: "t-invited", Email: "invited@example.com", Nickname: "InvitedOwner"},
		{ID: "t-rejected", Email: "rejected@example.com", Nickname: "RejectedOwner"},
	} {
		uCopy := u
		if err := db.Create(&uCopy).Error; err != nil {
			t.Fatalf("create user %s: %v", u.ID, err)
		}
	}
	joined := entity.TenantMembershipStatusJoined
	invited := entity.TenantMembershipStatusInvited
	rejected := entity.TenantMembershipStatusRejected
	for _, ut := range []entity.UserTenant{
		{ID: "ut-1", UserID: "u-invitee", TenantID: "t-joined", Role: "normal", Status: &joined},
		{ID: "ut-2", UserID: "u-invitee", TenantID: "t-invited", Role: "", Status: &invited},
		{ID: "ut-3", UserID: "u-invitee", TenantID: "t-rejected", Role: "", Status: &rejected},
	} {
		utCopy := ut
		if err := db.Create(&utCopy).Error; err != nil {
			t.Fatalf("create user_tenant %s: %v", ut.ID, err)
		}
	}

	daoInst := NewUserTenantDAO()
	list, err := daoInst.GetTenantsByUserID(t.Context(), db, "u-invitee")
	if err != nil {
		t.Fatalf("GetTenantsByUserID() error = %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("GetTenantsByUserID() count = %d, want 2 (%#v)", len(list), list)
	}
	gotByTenant := map[string]TenantInfoByUserID{}
	for _, item := range list {
		gotByTenant[item.TenantID] = *item
	}
	if gotByTenant["t-joined"].Status != entity.TenantMembershipStatusJoined {
		t.Fatalf("expected t-joined status=1, got %#v", gotByTenant["t-joined"])
	}
	if gotByTenant["t-invited"].Status != entity.TenantMembershipStatusInvited {
		t.Fatalf("expected t-invited status=2, got %#v", gotByTenant["t-invited"])
	}

	// Ensure GetTenantIDsByUserID strictly returns joined memberships only.
	activeIDs, err := daoInst.GetTenantIDsByUserID(t.Context(), db, "u-invitee")
	if err != nil {
		t.Fatalf("GetTenantIDsByUserID() error = %v", err)
	}
	if len(activeIDs) != 1 || activeIDs[0] != "t-joined" {
		t.Fatalf("GetTenantIDsByUserID() = %v, want [t-joined]", activeIDs)
	}
}

func TestGetOwnerByTenantIDUsesTenantIDWhenOwnerRowIsMissing(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&entity.UserTenant{}); err != nil {
		t.Fatalf("migrate user_tenant: %v", err)
	}

	owner, err := NewUserTenantDAO().GetOwnerByTenantID(t.Context(), db, "personal-tenant")
	if err != nil {
		t.Fatalf("GetOwnerByTenantID() error = %v", err)
	}
	if owner.UserID != "personal-tenant" || owner.TenantID != "personal-tenant" {
		t.Fatalf("GetOwnerByTenantID() = %#v, want tenant ID as the personal owner", owner)
	}
}
