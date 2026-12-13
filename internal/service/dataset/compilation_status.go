package dataset

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/ingestion/knowledge_compile"
	"ragflow/internal/permission"
	permissionresponse "ragflow/internal/permission/response"
)

// CompilationStatus is the dataset-level knowledge-compile lifecycle state
// surfaced by GET /datasets/:id/compilation/status.
//
// State takes one of idle/pending/running/paused/completed. Error is NOT a sixth
// state: it is a diagnostic attached to a pending/running/paused batch,
// so the frontend should test `error != ""` on its own (and hide the counts)
// rather than treating it as a peer of state.
type CompilationStatus struct {
	Kind            string     `json:"kind"`                        // normalized requested compile kind
	State           string     `json:"state"`                       // idle | pending | running | paused | completed
	Error           string     `json:"error,omitempty"`             // most recent batch diagnostic (empty when none)
	Progress        float64    `json:"progress"`                    // current claimed batch progress
	CurrentPhase    string     `json:"current_phase,omitempty"`     // current compiler phase
	ProgressMsg     string     `json:"progress_msg,omitempty"`      // bounded phase log for the UI
	Inflight        int        `json:"inflight"`                    // entries currently claimed (in-flight batch)
	Backlog         int        `json:"backlog"`                     // entries still waiting to be claimed
	LastCompletedAt *time.Time `json:"last_completed_at,omitempty"` // last backlog drain
	UpdatedAt       time.Time  `json:"updated_at"`                  // last scheduling-row activity
}

// GetDatasetCompilationStatus returns the scheduling-row lifecycle state for a
// dataset after verifying the caller can read it. When no row exists the
// dataset has never had any compile work, so the state is idle.
func (d *DatasetService) GetDatasetCompilationStatus(ctx context.Context, datasetID, kind string) (CompilationStatus, common.ErrorCode, error) {
	if datasetID == "" {
		return CompilationStatus{}, common.CodeDataError, errors.New("dataset_id is required")
	}
	if err := permission.NewDatabaseChecker(dao.DB).CheckResource(ctx, permission.ResourceRef{Kind: permission.ResourceKindDataset, ID: datasetID}, permission.OperationRead); err != nil {
		code, permissionErr := permissionresponse.Normalize(err)
		return CompilationStatus{}, code, permissionErr
	}
	requestedKind := strings.ToLower(strings.TrimSpace(kind))
	normalizedKind := normalizeCompilationKind(requestedKind)
	if requestedKind != "" && normalizedKind == "" {
		return CompilationStatus{}, common.CodeDataError, errors.New("unsupported compilation kind")
	}
	st := CompilationStatus{Kind: requestedKind, State: entity.DatasetStateIdle}
	db := dao.GetDB()
	if db == nil {
		return st, common.CodeSuccess, nil
	}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row entity.KnowledgeCompileDataset
		if err := tx.Where("dataset_id = ?", datasetID).First(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil // never compiled -> idle
			}
			return err
		}
		st.State = row.State
		if st.State == "" {
			st.State = entity.DatasetStateIdle
		}
		st.Error = row.ErrorMsg
		st.Progress = row.Progress
		st.CurrentPhase = row.CurrentPhase
		st.ProgressMsg = row.ProgressMsg
		var err error
		st.Inflight, err = countCompilationStatusEntries(ctx, tx, (entity.KnowledgeCompileInflight{}).TableName(), datasetID, normalizedKind)
		if err != nil {
			return err
		}
		st.Backlog, err = countCompilationStatusEntries(ctx, tx, (entity.KnowledgeCompileBacklog{}).TableName(), datasetID, normalizedKind)
		if err != nil {
			return err
		}
		if requestedKind != "" && st.Inflight == 0 && st.Backlog == 0 {
			st.State = entity.DatasetStateIdle
			st.Error = ""
			st.Progress = 0
			st.CurrentPhase = ""
			st.ProgressMsg = ""
		}
		st.LastCompletedAt = row.LastCompletedAt
		st.UpdatedAt = row.UpdatedAt
		return nil
	})
	if err != nil {
		return CompilationStatus{}, common.CodeServerError, err
	}
	return st, common.CodeSuccess, nil
}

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

func countCompilationStatusEntries(ctx context.Context, db *gorm.DB, table, datasetID, kind string) (int, error) {
	if kind == "" {
		return dao.CountKnowledgeCompileEntries(ctx, db, table, datasetID)
	}
	entries, err := dao.ListKnowledgeCompileEntries(ctx, db, table, datasetID)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, entry := range entries {
		if compilationStatusEntryMatches(entry, kind) {
			count++
		}
	}
	return count, nil
}

func compilationStatusEntryMatches(entry entity.KnowledgeCompileEntry, kind string) bool {
	for _, taskType := range entry.TaskTypes {
		if normalizeCompilationKind(taskType) == kind {
			return true
		}
	}
	if len(entry.TaskTypes) > 0 {
		return false
	}
	if len(entry.Variants) == 0 {
		// Legacy entries without routing metadata can affect every product kind.
		return true
	}
	for _, variant := range entry.Variants {
		if normalizeCompilationKind(variant) == kind {
			return true
		}
		if strings.EqualFold(strings.TrimSpace(variant), "structure") &&
			(kind == "Graph" || kind == "PageIndex" || (kind != "" && additionalStructureCompilationKinds[strings.ToLower(kind)] == kind)) {
			return true
		}
	}
	return false
}

func normalizeCompilationKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "wiki", "artifact":
		return "Wiki"
	case "tree", "raptor":
		return "Tree"
	case "graph", "knowledge_graph", "knowledgegraph":
		return "Graph"
	case "mindmap", "mind_map":
		return "Mindmap"
	case "pageindex", "page_index", "skill":
		return "PageIndex"
	default:
		return additionalStructureCompilationKinds[strings.ToLower(strings.TrimSpace(kind))]
	}
}
