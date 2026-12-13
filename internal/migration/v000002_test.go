package migration

import (
	"testing"

	"ragflow/internal/entity"
)

type llmUsageLogWithoutFailover struct {
	ID string `gorm:"column:id;size:64;not null;primaryKey"`
}

func (llmUsageLogWithoutFailover) TableName() string { return "llm_usage_log" }

func TestMigration000002AddLLMUsageFailoverColumnIdempotent(t *testing.T) {
	ctx := t.Context()
	db := openMigrationTestDB(t)

	if err := db.Migrator().CreateTable(&llmUsageLogWithoutFailover{}); err != nil {
		t.Fatalf("create legacy llm_usage_log: %v", err)
	}
	if db.Migrator().HasColumn(&entity.LLMUsageLog{}, "FailoverFromModelID") {
		t.Fatal("expected failover_from_model_id to be absent initially")
	}

	if err := addLLMUsageFailoverColumn(ctx, db); err != nil {
		t.Fatalf("first addLLMUsageFailoverColumn: %v", err)
	}
	if !db.Migrator().HasColumn(&entity.LLMUsageLog{}, "FailoverFromModelID") {
		t.Fatal("expected failover_from_model_id after migration 000002")
	}

	// Second call must be an idempotent no-op.
	if err := addLLMUsageFailoverColumn(ctx, db); err != nil {
		t.Fatalf("second addLLMUsageFailoverColumn: %v", err)
	}
}
