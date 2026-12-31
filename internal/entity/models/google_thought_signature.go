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

package models

import (
	"bytes"
	"encoding/base64"
	"strings"
	"sync"
)

const (
	googleSkipThoughtSignatureValidator = "skip_thought_signature_validator"
	googleThoughtSignatureCacheMax      = 4096
)

type googleThoughtSignatureStore struct {
	mu      sync.Mutex
	max     int
	entries map[string][]byte
	order   []string
}

func newGoogleThoughtSignatureStore(max int) *googleThoughtSignatureStore {
	if max <= 0 {
		max = googleThoughtSignatureCacheMax
	}
	return &googleThoughtSignatureStore{
		max:     max,
		entries: make(map[string][]byte, max),
	}
}

func (s *googleThoughtSignatureStore) remember(callID string, sig []byte) {
	if callID == "" || len(sig) == 0 {
		return
	}
	cp := bytes.Clone(sig)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.entries[callID]; !exists {
		if len(s.entries) >= s.max && len(s.order) > 0 {
			oldest := s.order[0]
			s.order = s.order[1:]
			delete(s.entries, oldest)
		}
		s.order = append(s.order, callID)
	}
	s.entries[callID] = cp
}

func (s *googleThoughtSignatureStore) lookup(callID string) []byte {
	if callID == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sig, ok := s.entries[callID]
	if !ok || len(sig) == 0 {
		return nil
	}
	return bytes.Clone(sig)
}

var defaultGoogleThoughtSignatures = newGoogleThoughtSignatureStore(googleThoughtSignatureCacheMax)

func rememberGoogleThoughtSignature(callID string, sig []byte) {
	defaultGoogleThoughtSignatures.remember(callID, sig)
}

func lookupGoogleThoughtSignature(callID string) []byte {
	return defaultGoogleThoughtSignatures.lookup(callID)
}

func decodeGoogleThoughtSignature(toolCall map[string]interface{}, callID string) []byte {
	if raw, ok := toolCall["thought_signature"]; ok {
		switch v := raw.(type) {
		case []byte:
			if len(v) > 0 {
				return bytes.Clone(v)
			}
		case string:
			trimmed := strings.TrimSpace(v)
			if trimmed != "" {
				if decoded, err := base64.StdEncoding.DecodeString(trimmed); err == nil && len(decoded) > 0 {
					return decoded
				}
				if decoded, err := base64.RawStdEncoding.DecodeString(trimmed); err == nil && len(decoded) > 0 {
					return decoded
				}
			}
		}
	}
	return lookupGoogleThoughtSignature(callID)
}

func isGeminiThoughtSignatureRequired(modelName string) bool {
	name := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(modelName)), "models/")
	return strings.HasPrefix(name, "gemini-3") || strings.HasPrefix(name, "gemini-4")
}
