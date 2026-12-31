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
	"errors"

	"gorm.io/gorm"
	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/ingestion/knowledge_compile"
	"ragflow/internal/permission"
	permissionresponse "ragflow/internal/permission/response"
)

// PauseDatasetCompilation pauses dataset-level compilation for datasetID after
// verifying update access. Works via the process scheduler when initialized or
// updates the scheduling row directly via DB otherwise.
func (d *DatasetService) PauseDatasetCompilation(ctx context.Context, datasetID, reason string) (CompilationStatus, common.ErrorCode, error) {
	if datasetID == "" {
		return CompilationStatus{}, common.CodeDataError, errors.New("dataset_id is required")
	}
	if err := permission.NewDatabaseChecker(dao.DB).CheckResource(ctx, permission.ResourceRef{Kind: permission.ResourceKindDataset, ID: datasetID}, permission.OperationUpdate); err != nil {
		code, permissionErr := permissionresponse.Normalize(err)
		return CompilationStatus{}, code, permissionErr
	}
	if knowledge_compile.DefaultClaimer() != nil {
		if err := knowledge_compile.PauseDataset(ctx, datasetID, reason); err != nil {
			return CompilationStatus{}, common.CodeServerError, err
		}
	} else if db := dao.GetDB(); db != nil {
		if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var row entity.KnowledgeCompileDataset
			if err := tx.Where("dataset_id = ?", datasetID).First(&row).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil
				}
				return err
			}
			row.ClaimOwner = ""
			row.ClaimToken = ""
			row.ClaimExpiresAt = nil
			row.State = entity.DatasetStatePaused
			if reason != "" {
				row.ErrorMsg = reason
			}
			return tx.Save(&row).Error
		}); err != nil {
			return CompilationStatus{}, common.CodeServerError, err
		}
	}
	return d.GetDatasetCompilationStatus(ctx, datasetID, "")
}

// ResumeDatasetCompilation resumes a paused dataset compilation back to pending
// (if backlog is non-empty) or idle and wakes compile workers.
func (d *DatasetService) ResumeDatasetCompilation(ctx context.Context, datasetID string) (CompilationStatus, common.ErrorCode, error) {
	if datasetID == "" {
		return CompilationStatus{}, common.CodeDataError, errors.New("dataset_id is required")
	}
	if err := permission.NewDatabaseChecker(dao.DB).CheckResource(ctx, permission.ResourceRef{Kind: permission.ResourceKindDataset, ID: datasetID}, permission.OperationUpdate); err != nil {
		code, permissionErr := permissionresponse.Normalize(err)
		return CompilationStatus{}, code, permissionErr
	}
	if knowledge_compile.DefaultClaimer() != nil {
		if err := knowledge_compile.ResumeDataset(ctx, datasetID); err != nil {
			return CompilationStatus{}, common.CodeServerError, err
		}
	} else if db := dao.GetDB(); db != nil {
		if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var row entity.KnowledgeCompileDataset
			if err := tx.Where("dataset_id = ?", datasetID).First(&row).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil
				}
				return err
			}
			if row.State != entity.DatasetStatePaused {
				return nil
			}
			backlogCount, err := dao.CountKnowledgeCompileEntries(ctx, tx, (entity.KnowledgeCompileBacklog{}).TableName(), datasetID)
			if err != nil {
				return err
			}
			if backlogCount > 0 {
				row.State = entity.DatasetStatePending
			} else {
				row.State = entity.DatasetStateIdle
			}
			row.ErrorMsg = ""
			row.ClaimOwner = ""
			row.ClaimToken = ""
			row.ClaimExpiresAt = nil
			return tx.Save(&row).Error
		}); err != nil {
			return CompilationStatus{}, common.CodeServerError, err
		}
	}
	return d.GetDatasetCompilationStatus(ctx, datasetID, "")
}
