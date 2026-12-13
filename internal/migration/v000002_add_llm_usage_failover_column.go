package migration

import (
	"context"

	"gorm.io/gorm"
)

func init() {
	register("Add failover_from_model_id column to llm_usage_log", addLLMUsageFailoverColumn)
}

type llmUsageLogWithFailover struct {
	FailoverFromModelID string `gorm:"column:failover_from_model_id;size:64;not null;default:''"`
}

func (llmUsageLogWithFailover) TableName() string { return "llm_usage_log" }

func addLLMUsageFailoverColumn(ctx context.Context, db *gorm.DB) error {
	m := db.WithContext(ctx).Migrator()
	model := &llmUsageLogWithFailover{}
	if !m.HasTable(model) || m.HasColumn(model, "FailoverFromModelID") {
		return nil
	}
	return m.AddColumn(model, "FailoverFromModelID")
}
