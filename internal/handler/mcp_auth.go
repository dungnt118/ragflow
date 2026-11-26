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

package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	mcpclient "ragflow/internal/mcp/client"
)

const (
	// HeaderMCPAuthorization carries the dynamic user credential intended for
	// outbound MCP servers (distinct from RAGFlow's own Authorization header).
	HeaderMCPAuthorization         = "X-MCP-Authorization"
	MaxMCPAuthorizationHeaderBytes = 16384
)

// MCPDynamicAuthMiddleware extracts an optional X-MCP-Authorization header onto
// the request context for downstream dynamic outbound MCP servers. Absence or
// blank header passes through cleanly so legacy workflows remain unaffected.
func MCPDynamicAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader(HeaderMCPAuthorization)
		if strings.TrimSpace(raw) == "" {
			c.Next()
			return
		}
		if len(raw) > MaxMCPAuthorizationHeaderBytes || hasControlChars(raw) {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"code":    common.CodeArgumentError,
				"data":    nil,
				"message": "Invalid X-MCP-Authorization header.",
			})
			return
		}
		c.Request = c.Request.WithContext(mcpclient.WithRuntimeAuth(c.Request.Context(), raw))
		c.Next()
	}
}

func hasControlChars(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b < 0x20 || b == 0x7f {
			return true
		}
	}
	return false
}
