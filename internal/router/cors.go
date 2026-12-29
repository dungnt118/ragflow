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

package router

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"

	"ragflow/internal/ext/gateway"
)

const (
	corsAllowMethods  = "GET, POST, PUT, PATCH, DELETE, OPTIONS"
	corsAllowHeaders  = "Authorization, Content-Type, X-MCP-Authorization"
	corsExposeHeaders = "X-RAGFlow-Error-Scope, Retry-After"
	corsMaxAge        = "86400"
)

type corsPolicy struct {
	disabled bool
	allowAll bool
	allowed  []string
}

func resolveCORSPolicy() corsPolicy {
	raw, exists := os.LookupEnv("RAGFLOW_CORS_ALLOWED_ORIGINS")
	if !exists {
		return corsPolicy{allowAll: true}
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.EqualFold(trimmed, "off") || strings.EqualFold(trimmed, "none") {
		return corsPolicy{disabled: true}
	}
	if trimmed == "*" {
		return corsPolicy{allowAll: true}
	}
	allowed := make([]string, 0)
	hasEntries := false
	for _, part := range strings.Split(trimmed, ",") {
		origin := strings.TrimRight(strings.TrimSpace(part), "/")
		if origin == "" {
			continue
		}
		hasEntries = true
		if origin == "*" {
			return corsPolicy{allowAll: true}
		}
		if normalized, err := gateway.NormalizeOriginPattern(origin); err == nil {
			allowed = append(allowed, normalized)
		}
	}
	if !hasEntries {
		return corsPolicy{disabled: true}
	}
	return corsPolicy{allowed: allowed}
}

// CORSMiddleware handles browser preflight and cross-origin headers on RAGFlow APIs.
// Unset RAGFLOW_CORS_ALLOWED_ORIGINS defaults to Allow-All '*' (DEC-03) without
// Access-Control-Allow-Credentials so cross-origin embedding and testing work out of box.
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		policy := resolveCORSPolicy()
		if policy.disabled {
			c.Next()
			return
		}

		reqOrigin := strings.TrimRight(strings.TrimSpace(c.GetHeader("Origin")), "/")
		if reqOrigin == "" {
			c.Next()
			return
		}
		if policy.allowAll {
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Methods", corsAllowMethods)
			c.Header("Access-Control-Allow-Headers", corsAllowHeaders)
			c.Header("Access-Control-Expose-Headers", corsExposeHeaders)
			c.Header("Access-Control-Max-Age", corsMaxAge)
			if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
			c.Next()
			return
		}

		c.Writer.Header().Add("Vary", "Origin")
		if c.Request.Method == http.MethodOptions {
			c.Writer.Header().Add("Vary", "Access-Control-Request-Method")
			c.Writer.Header().Add("Vary", "Access-Control-Request-Headers")
		}
		originMatched := gateway.MatchStrictOriginList(policy.allowed, reqOrigin)
		if originMatched {
			c.Header("Access-Control-Allow-Origin", reqOrigin)
			c.Header("Access-Control-Allow-Methods", corsAllowMethods)
			c.Header("Access-Control-Allow-Headers", corsAllowHeaders)
			c.Header("Access-Control-Expose-Headers", corsExposeHeaders)
			c.Header("Access-Control-Max-Age", corsMaxAge)
			if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
			c.Next()
			return
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	}
}
