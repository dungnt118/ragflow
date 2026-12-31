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

package component

import (
	"context"
	"testing"
	"time"

	"ragflow/internal/entity/models"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

func TestRoundLimitedChatModelSkipsToolChoiceWhenNoTools(t *testing.T) {
	t.Run("no tools bound omits ToolChoiceForbidden", func(t *testing.T) {
		m := &roundLimitedChatModel{remaining: 0, hasTools: false}
		opts := m.roundOptions(nil)
		co := model.GetCommonOptions(nil, opts...)
		if co != nil && co.ToolChoice != nil {
			t.Fatalf("expected nil ToolChoice when no tools bound, got %v", *co.ToolChoice)
		}
	})

	t.Run("tools bound attaches ToolChoiceForbidden on final round", func(t *testing.T) {
		m := &roundLimitedChatModel{remaining: 0, hasTools: true}
		opts := m.roundOptions(nil)
		co := model.GetCommonOptions(nil, opts...)
		if co == nil || co.ToolChoice == nil || *co.ToolChoice != schema.ToolChoiceForbidden {
			t.Fatalf("expected ToolChoiceForbidden when tools bound, got %+v", co)
		}
	})

	t.Run("per-call tools trigger ToolChoiceForbidden on final round", func(t *testing.T) {
		m := &roundLimitedChatModel{remaining: 0, hasTools: false}
		opts := m.roundOptions([]model.Option{model.WithTools([]*schema.ToolInfo{{Name: "mcp_guide_overview_0"}})})
		co := model.GetCommonOptions(nil, opts...)
		if co == nil || co.ToolChoice == nil || *co.ToolChoice != schema.ToolChoiceForbidden {
			t.Fatalf("expected ToolChoiceForbidden when per-call tools present, got %+v", co)
		}
	})

	t.Run("WithTools sets hasTools accurately", func(t *testing.T) {
		base := &roundLimitedChatModel{ToolCallingChatModel: &retryTestChatModel{}, remaining: 1}
		boundEmpty, err := base.WithTools(nil)
		if err != nil {
			t.Fatal(err)
		}
		if boundEmpty.(*roundLimitedChatModel).hasTools {
			t.Fatal("expected hasTools=false for empty tool list")
		}
		boundOne, err := base.WithTools([]*schema.ToolInfo{{Name: "retrieval"}})
		if err != nil {
			t.Fatal(err)
		}
		if !boundOne.(*roundLimitedChatModel).hasTools {
			t.Fatal("expected hasTools=true when tools are bound")
		}
		swapped := boundOne.(*roundLimitedChatModel).withSwappedModel(&retryTestChatModel{}, "backup")
		if !swapped.hasTools {
			t.Fatal("expected withSwappedModel to preserve hasTools")
		}
	})
}

type invalidRequestTestChatModel struct {
	generateCalls int
	err           error
}

func (m *invalidRequestTestChatModel) WithTools([]*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	return m, nil
}

func (m *invalidRequestTestChatModel) Generate(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	m.generateCalls++
	return nil, m.err
}

func (m *invalidRequestTestChatModel) Stream(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, m.err
}

func TestRoundLimitedChatModelDoesNotRetryInvalidRequestError(t *testing.T) {
	inner := &invalidRequestTestChatModel{
		err: &models.APIStatusError{
			Status: 400,
			Body:   `{"error":{"type":"invalid_request_error","message":"bad tool schema"}}`,
		},
	}
	m := &roundLimitedChatModel{
		ToolCallingChatModel: inner,
		remaining:            2,
		maxRetries:           3,
		initialDelay:         time.Millisecond,
	}
	_, err := m.Generate(context.Background(), []*schema.Message{schema.UserMessage("hi")})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if inner.generateCalls != 1 {
		t.Fatalf("expected 1 generate call without retries on invalid_request_error, got %d", inner.generateCalls)
	}
}
