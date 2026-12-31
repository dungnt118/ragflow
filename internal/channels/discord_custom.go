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

package channels

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ragflow/internal/channels/core"
)

// typingChannel is a channel that can show a typing indicator while a reply is
// being prepared.
type typingChannel interface {
	startTyping(ctx context.Context, chatID string) context.CancelFunc
}

// startInboundTyping shows the typing indicator on channels that support it and
// returns the function that stops it.
func startInboundTyping(ctx context.Context, ch core.Channel, chatID string) context.CancelFunc {
	if typing, ok := ch.(typingChannel); ok {
		return typing.startTyping(ctx, chatID)
	}
	return func() {}
}

func (c *discordChannel) startTyping(ctx context.Context, chatID string) context.CancelFunc {
	chatID = strings.TrimSpace(chatID)
	if chatID == "" {
		return func() {}
	}
	typingCtx, cancel := context.WithCancel(ctx)
	c.sendTypingAction(typingCtx, chatID)

	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(8 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-typingCtx.Done():
				return
			case <-ticker.C:
				c.sendTypingAction(typingCtx, chatID)
			}
		}
	}()

	return func() {
		cancel()
		<-done
	}
}

func (c *discordChannel) sendTypingAction(ctx context.Context, chatID string) {
	if ctx.Err() != nil {
		return
	}
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_ = c.requestJSON(reqCtx, http.MethodPost, "/channels/"+url.PathEscape(chatID)+"/typing", nil, nil)
}
