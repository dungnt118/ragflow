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

// Package recovery isolates stale-RUNNING ingestion task recovery (PACK-P2-4).
// When an ingestor container crashes or restarts mid-parse and the broker
// message is lost or exhausted, tasks can remain stranded in RUNNING forever,
// causing external UPSERT_API calls to return HTTP 409 DOCUMENT_BUSY indefinitely.
// This package detects stale RUNNING tasks with zero active worker/broker lease,
// safely requeues them up to MaxRetries, and transitions persistently failing
// tasks to FAILED while clearing document progress.
package recovery

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/engine/kvrocks"
	"ragflow/internal/entity"
)

const (
	defaultLeaseTimeout     = 10 * time.Minute
	defaultStartupGrace     = 30 * time.Second
	defaultMaxRecoveries    = 2
	defaultBatchSize        = 100
	recoveryAttemptKeyPref  = "ragflow:ext:running_recovery:attempts:v1:"
	recoveryAttemptTTL      = 24 * time.Hour
	staleRunningFailMessage = "Task recovered from stale RUNNING state after worker interruption (exceeded recovery retries)."
)

// Config controls stale RUNNING ingestion task recovery.
type Config struct {
	Enabled      bool
	LeaseTimeout time.Duration
	StartupGrace time.Duration
	MaxRetries   int
	BatchSize    int
}

// DefaultConfig reads recovery settings from environment variables with safe
// production defaults.
func DefaultConfig() Config {
	cfg := Config{
		Enabled:      true,
		LeaseTimeout: defaultLeaseTimeout,
		StartupGrace: defaultStartupGrace,
		MaxRetries:   defaultMaxRecoveries,
		BatchSize:    defaultBatchSize,
	}
	if v := strings.TrimSpace(os.Getenv("RAGFLOW_STALE_RUNNING_RECOVERY_ENABLED")); v != "" {
		cfg.Enabled = !strings.EqualFold(v, "false") && v != "0" && !strings.EqualFold(v, "off")
	}
	if secs := parsePositiveIntEnv("RAGFLOW_STALE_RUNNING_LEASE_SECONDS"); secs > 0 {
		cfg.LeaseTimeout = time.Duration(secs) * time.Second
	}
	if secs := parsePositiveIntEnv("RAGFLOW_STALE_RUNNING_STARTUP_GRACE_SECONDS"); secs >= 0 {
		if strings.TrimSpace(os.Getenv("RAGFLOW_STALE_RUNNING_STARTUP_GRACE_SECONDS")) != "" {
			cfg.StartupGrace = time.Duration(secs) * time.Second
		}
	}
	if n := parsePositiveIntEnv("RAGFLOW_STALE_RUNNING_MAX_RETRIES"); n >= 0 {
		if strings.TrimSpace(os.Getenv("RAGFLOW_STALE_RUNNING_MAX_RETRIES")) != "" {
			cfg.MaxRetries = n
		}
	}
	return cfg
}

func parsePositiveIntEnv(key string) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return -1
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return -1
	}
	return n
}

// Hooks connects the isolated recovery algorithm to ingestor runtime primitives
// without importing internal/ingestion/service or internal/service.
type Hooks struct {
	DB               *gorm.DB
	KV               *kvrocks.Client
	IsLocallyClaimed func(taskID string) bool
	BrokerIdle       func() (bool, error)
	RequeueTask      func(ctx context.Context, task *entity.IngestionTask) error
	MarkTaskFailed   func(ctx context.Context, task *entity.IngestionTask, reason string) error
	Now              func() time.Time
}

// Result summarizes one recovery sweep.
type Result struct {
	Inspected int
	Requeued  int
	Failed    int
	Skipped   int
}

var (
	attemptMu  sync.Mutex
	attemptMem = make(map[string]int)
)

// ResetAttemptCounterForTest clears in-memory attempt counters in unit tests.
func ResetAttemptCounterForTest() {
	attemptMu.Lock()
	attemptMem = make(map[string]int)
	attemptMu.Unlock()
}

// RecoverStaleRunningTasks inspects RUNNING tasks older than staleAge and
// recovers stranded ones whose worker and broker message are gone.
func RecoverStaleRunningTasks(ctx context.Context, cfg Config, hooks Hooks, startup bool) (Result, error) {
	var res Result
	if !cfg.Enabled || hooks.DB == nil {
		return res, nil
	}

	if hooks.BrokerIdle != nil {
		idle, err := hooks.BrokerIdle()
		if err != nil {
			return res, err
		}
		if !idle {
			// Active or unacked messages exist in the broker; do not interfere
			// with in-flight workers or pending redeliveries.
			return res, nil
		}
	}

	nowFn := hooks.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn()

	staleAge := cfg.LeaseTimeout
	if startup {
		staleAge = cfg.StartupGrace
	}
	if staleAge < 0 {
		staleAge = 0
	}
	batchSize := cfg.BatchSize
	if batchSize <= 0 {
		batchSize = defaultBatchSize
	}

	beforeMillis := now.Add(-staleAge).UnixMilli()
	taskDAO := dao.NewIngestionTaskDAO()
	tasks, err := taskDAO.ListByStatusUpdatedBefore(ctx, hooks.DB, common.RUNNING, beforeMillis, batchSize)
	if err != nil {
		return res, fmt.Errorf("list stale RUNNING tasks: %w", err)
	}
	res.Inspected = len(tasks)
	if len(tasks) == 0 {
		return res, nil
	}

	for _, task := range tasks {
		if task == nil || strings.TrimSpace(task.ID) == "" {
			continue
		}
		if hooks.IsLocallyClaimed != nil && hooks.IsLocallyClaimed(task.ID) {
			res.Skipped++
			continue
		}
		if hasRecentKVProgress(ctx, hooks.KV, task, beforeMillis) {
			res.Skipped++
			continue
		}

		claimNowMillis := nowFn().UnixMilli()
		won, claimErr := taskDAO.ClaimStaleStatus(ctx, hooks.DB, task.ID, common.RUNNING, beforeMillis, claimNowMillis)
		if claimErr != nil {
			common.Warn("running recovery: claim stale RUNNING task failed",
				zap.String("task_id", task.ID),
				zap.Error(claimErr))
			continue
		}
		if !won {
			res.Skipped++
			continue
		}

		attempts := incrementRecoveryAttempt(ctx, hooks.KV, task.ID)
		if attempts <= cfg.MaxRetries && hooks.RequeueTask != nil {
			moved, casErr := taskDAO.UpdateStatusIfCurrent(ctx, hooks.DB, task.ID, []string{common.RUNNING}, common.SCHEDULED)
			if casErr != nil {
				common.Warn("running recovery: CAS RUNNING->SCHEDULED failed",
					zap.String("task_id", task.ID),
					zap.Error(casErr))
				continue
			}
			if !moved {
				res.Skipped++
				continue
			}
			task.Status = common.SCHEDULED
			if reqErr := hooks.RequeueTask(ctx, task); reqErr != nil {
				common.Warn("running recovery: requeue failed; marking task FAILED",
					zap.String("task_id", task.ID),
					zap.Int("attempt", attempts),
					zap.Error(reqErr))
				if failErr := settleFailedTask(ctx, hooks, task, fmt.Sprintf("Task recovery requeue failed: %v", reqErr)); failErr != nil {
					common.Warn("running recovery: mark failed after requeue error failed",
						zap.String("task_id", task.ID),
						zap.Error(failErr))
				} else {
					res.Failed++
				}
				continue
			}
			res.Requeued++
			common.Warn("running recovery: requeued stranded RUNNING ingestion task",
				zap.String("task_id", task.ID),
				zap.String("document_id", task.DocumentID),
				zap.Int("attempt", attempts),
				zap.Int("max_retries", cfg.MaxRetries),
				zap.Bool("startup", startup))
			continue
		}

		if failErr := settleFailedTask(ctx, hooks, task, staleRunningFailMessage); failErr != nil {
			common.Warn("running recovery: settle stranded RUNNING task as FAILED failed",
				zap.String("task_id", task.ID),
				zap.Error(failErr))
			continue
		}
		res.Failed++
		common.Warn("running recovery: marked repeatedly stranded RUNNING task as FAILED",
			zap.String("task_id", task.ID),
			zap.String("document_id", task.DocumentID),
			zap.Int("attempts", attempts),
			zap.Int("max_retries", cfg.MaxRetries))
	}

	return res, nil
}

func settleFailedTask(ctx context.Context, hooks Hooks, task *entity.IngestionTask, reason string) error {
	if hooks.MarkTaskFailed != nil {
		if err := hooks.MarkTaskFailed(ctx, task, reason); err != nil {
			return err
		}
	} else {
		_, err := dao.NewIngestionTaskDAO().UpdateStatusIfCurrent(ctx, hooks.DB, task.ID, []string{common.RUNNING, common.SCHEDULED}, common.FAILED)
		if err != nil {
			return err
		}
	}
	// Reset document progress to -1 so UI and UPSERT_API no longer see a stuck
	// in-progress document.
	if hooks.DB != nil && strings.TrimSpace(task.DocumentID) != "" {
		_ = hooks.DB.WithContext(ctx).Model(&entity.Document{}).
			Where("id = ?", task.DocumentID).
			Updates(map[string]any{"progress": float64(-1)}).Error
	}
	return nil
}

func incrementRecoveryAttempt(ctx context.Context, kv *kvrocks.Client, taskID string) int {
	if kv != nil {
		key := recoveryAttemptKeyPref + taskID
		if n, err := kv.IncrBy(ctx, key, 1); err == nil && n > 0 {
			_ = kv.Expire(ctx, key, recoveryAttemptTTL)
			return int(n)
		}
	}
	attemptMu.Lock()
	attemptMem[taskID]++
	n := attemptMem[taskID]
	attemptMu.Unlock()
	return n
}

// hasRecentKVProgress checks whether the ingestprogress KV snapshot for this
// task's pipeline run was refreshed after beforeMillis, indicating an active
// worker is still reporting progress even if ingestion_task.update_time was not
// bumped recently.
func hasRecentKVProgress(ctx context.Context, kv *kvrocks.Client, task *entity.IngestionTask, beforeMillis int64) bool {
	if kv == nil || task == nil || task.PipelineLogID == nil {
		return false
	}
	logID := strings.TrimSpace(*task.PipelineLogID)
	if logID == "" {
		return false
	}
	// Key format matches internal/service/ingestprogress/progress.go:
	// ingestprogress.Key(pipelineLogID) == "ingest:progress:" + pipelineLogID.
	raw, err := kv.Get(ctx, "ingest:progress:"+logID)
	if err != nil || strings.TrimSpace(raw) == "" {
		return false
	}
	var snap struct {
		UpdatedAt time.Time `json:"updated_at"`
	}
	if err := json.Unmarshal([]byte(raw), &snap); err != nil || snap.UpdatedAt.IsZero() {
		return false
	}
	return snap.UpdatedAt.UnixMilli() >= beforeMillis
}
