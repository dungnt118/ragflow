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

func TestDisplayTenantMembershipRoleAndInviteConstant(t *testing.T) {
	if TenantRoleInvite != "invite" {
		t.Fatalf("TenantRoleInvite = %q, want %q", TenantRoleInvite, "invite")
	}
	cases := []struct {
		role   string
		status string
		want   string
	}{
		{"", entity.TenantMembershipStatusInvited, "invite"},
		{"   ", entity.TenantMembershipStatusInvited, "invite"},
		{"invite", entity.TenantMembershipStatusInvited, "invite"},
		{"normal", entity.TenantMembershipStatusJoined, "normal"},
		{"owner", entity.TenantMembershipStatusJoined, "owner"},
		{"", entity.TenantMembershipStatusJoined, ""},
	}
	for _, tc := range cases {
		if got := displayTenantMembershipRole(tc.role, tc.status); got != tc.want {
			t.Errorf("displayTenantMembershipRole(%q, %q) = %q, want %q", tc.role, tc.status, got, tc.want)
		}
	}
}
