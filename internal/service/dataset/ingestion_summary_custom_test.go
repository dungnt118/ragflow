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

package dataset

import (
	"context"
	"testing"

	"ragflow/internal/dao"
	"ragflow/internal/entity"
)

func TestGetDownloadStatusCountsTerminalSyncFail(t *testing.T) {
	db := setupServiceTestDB(t)
	pushServiceDB(t, db)

	if err := db.Create(&entity.Connector{
		ID: "conn-fail", TenantID: "tenant-1", Name: "failed-conn", Source: "web_crawler", InputType: "poll", Config: entity.ConnectorConfig{}, Status: dao.SyncStatusFail,
	}).Error; err != nil {
		t.Fatalf("create connector: %v", err)
	}
	if err := db.Create(&entity.Connector2Kb{ID: "map-fail", ConnectorID: "conn-fail", KbID: "dataset-fail"}).Error; err != nil {
		t.Fatalf("create mapping: %v", err)
	}
	if err := db.Create(&entity.SyncLogs{
		ID: "task-fail-latest", ConnectorID: "conn-fail", KbID: "dataset-fail", TaskType: dao.TaskTypeSync,
		Status: dao.SyncStatusFail, ErrorCount: 3, BaseModel: entity.BaseModel{UpdateTime: downloadInt64Pointer(1000)},
	}).Error; err != nil {
		t.Fatalf("create sync log: %v", err)
	}

	svc := NewDatasetService()
	status, err := svc.getDownloadStatus(context.Background(), "dataset-fail")
	if err != nil {
		t.Fatalf("getDownloadStatus: %v", err)
	}
	if status.FailCount != 3 {
		t.Fatalf("status.FailCount = %d, want 3", status.FailCount)
	}
}
