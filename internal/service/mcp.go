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

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/eino-contrib/jsonschema"
	"gorm.io/gorm"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	mcpclient "ragflow/internal/mcp/client"
	"ragflow/internal/permission"
	permissionresponse "ragflow/internal/permission/response"
	"ragflow/internal/server"
)

const (
	mcpServerTypeSSE            = "sse"
	mcpServerTypeStreamableHTTP = "streamable-http"
	mcpServerPreviewID          = "preview"
	defaultMCPFetchTimeoutSec   = 10
	mcpPermissionBatchSize      = 256
	mcpServerDateFormat         = "2006-01-02T15:04:05"
	maskedMCPSecret             = "********"
)

// MCPService handles MCP server operations.
type MCPService struct {
	mcpServerDAO *dao.MCPServerDAO
}

// NewMCPService creates an MCP service.
func NewMCPService() *MCPService {
	return &MCPService{
		mcpServerDAO: dao.NewMCPServerDAO(),
	}
}

// CreateMCPServerRequest is the request payload for creating an MCP server.
type CreateMCPServerRequest struct {
	Name        string          `json:"name"`
	URL         string          `json:"url"`
	ServerType  string          `json:"server_type"`
	Description *string         `json:"description,omitempty"`
	Variables   json.RawMessage `json:"variables,omitempty"`
	Headers     json.RawMessage `json:"headers,omitempty"`
	Timeout     float64         `json:"timeout,omitempty"`
}

// CreateMCPServerResponse is the response payload for creating an MCP server.
type CreateMCPServerResponse struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"tenant_id"`
	Name        string         `json:"name"`
	URL         string         `json:"url"`
	ServerType  string         `json:"server_type"`
	Description *string        `json:"description,omitempty"`
	Variables   entity.JSONMap `json:"variables"`
	Headers     entity.JSONMap `json:"headers"`
}

// UpdateMCPServerRequest is the raw request payload for updating an MCP server.
type UpdateMCPServerRequest map[string]json.RawMessage

// MCPServerListItem is an MCP server item in the list response.
type MCPServerListItem struct {
	ID                 string         `json:"id"`
	UserID             string         `json:"user_id"`
	TenantID           string         `json:"tenant_id"`
	Nickname           string         `json:"nickname"`
	Name               string         `json:"name"`
	ServerType         string         `json:"server_type"`
	URL                string         `json:"url"`
	Description        *string        `json:"description"`
	Variables          entity.JSONMap `json:"variables"`
	CreateDate         *string        `json:"create_date"`
	UpdateDate         *string        `json:"update_date"`
	OperatorPermission int32          `json:"operator_permission,omitempty"`
}

// ListMCPServersResponse is the response payload for listing MCP servers.
type ListMCPServersResponse struct {
	MCPServers []*MCPServerListItem `json:"mcp_servers"`
	Total      int64                `json:"total"`
}

const maxMCPFetchTimeoutSec = 60

// CreateMCPServer creates an MCP server in the caller's owned tenant.
func (s *MCPService) CreateMCPServer(ctx context.Context, req CreateMCPServerRequest) (*CreateMCPServerResponse, common.ErrorCode, error) {
	userID := permission.UserIDFromContext(ctx)
	if userID == "" {
		code, normalized := permissionresponse.Normalize(permission.ErrUnauthenticated)
		return nil, code, normalized
	}
	if req.Timeout < 0 || req.Timeout > maxMCPFetchTimeoutSec {
		return nil, common.CodeDataError, errors.New("invalid timeout")
	}
	if !isValidMCPServerType(req.ServerType) {
		return nil, common.CodeDataError, errors.New("unsupported MCP server type")
	}

	if err := common.ValidateNameRunes(req.Name, common.NameLimit255); err != nil {
		return nil, common.CodeDataError, err
	}
	if req.URL == "" {
		return nil, common.CodeDataError, errors.New("invalid url")
	}

	tenantID, err := requireCurrentTenantID(ctx)
	if err != nil {
		code, normalized := permissionresponse.Normalize(err)
		return nil, code, normalized
	}
	if err := permission.NewDatabaseChecker(dao.DB).CheckFeature(ctx, "mcp", permission.ActionWrite); err != nil {
		code, normalized := permissionresponse.Normalize(err)
		return nil, code, normalized
	}

	name, err := common.UniqueName(req.Name, common.NameLimit255, func(candidate string) (bool, error) {
		return s.mcpServerDAO.ExistsByNameAndTenant(ctx, dao.DB, candidate, tenantID)
	})
	if err != nil {
		return nil, common.CodeServerError, err
	}
	req.Name = name

	headers := safeJSONMap(req.Headers)
	variables := safeJSONMap(req.Variables)
	delete(variables, "tools")
	if _, err := prepareMCPAuthConfig(req.URL, nil, variables, headers); err != nil {
		return nil, common.CodeDataError, err
	}

	tools, err := fetchMCPTools(ctx, req.URL, req.ServerType, headers, variables, req.Timeout)
	if err != nil {
		return nil, common.CodeDataError, err
	}
	variables["tools"] = tools

	server := &entity.MCPServer{
		ID:          common.GenerateUUID(),
		Name:        req.Name,
		UserID:      userID,
		TenantID:    tenantID,
		URL:         req.URL,
		ServerType:  req.ServerType,
		Description: req.Description,
		Variables:   variables,
		Headers:     headers,
	}

	if err = dao.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.mcpServerDAO.CreateMCPServer(ctx, tx, server); err != nil {
			return err
		}
		return permission.NewDatabaseChecker(tx).GrantResourceOwner(ctx, permission.ResourceRef{Kind: permission.ResourceKindMCPServer, ID: server.ID})
	}); err != nil {
		return nil, common.CodeDataError, fmt.Errorf("failed to create MCP server: %w", err)
	}

	return &CreateMCPServerResponse{
		ID:          server.ID,
		TenantID:    server.TenantID,
		Name:        server.Name,
		URL:         server.URL,
		ServerType:  server.ServerType,
		Description: server.Description,
		Variables:   MCPVariablesForResponse(server.Variables),
		Headers:     MCPHeadersForResponse(server.Headers),
	}, common.CodeSuccess, nil
}

func optionalFloat64(req UpdateMCPServerRequest, key string, defaultValue float64) (float64, error) {
	raw, ok := req[key]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return defaultValue, nil
	}

	var value float64
	if err := json.Unmarshal(raw, &value); err == nil {
		return value, nil
	}

	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return defaultValue, fmt.Errorf("%s must be a number", key)
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return defaultValue, fmt.Errorf("%s must be a number", key)
	}
	return value, nil
}

func fetchMCPTools(ctx context.Context, url, serverType string, headers, variables entity.JSONMap, timeoutSeconds float64) (map[string]interface{}, error) {
	if timeoutSeconds <= 0 {
		timeoutSeconds = defaultMCPFetchTimeoutSec
	}
	timeout := time.Duration(timeoutSeconds * float64(time.Second))
	policy := mcpclient.ExtractAuthPolicy(variables)
	if policy.Mode == mcpclient.AuthModeDynamic && !server.MCPDynamicAuthEnabled() {
		return nil, mcpclient.ErrMCPDynamicAuthDisabled
	}

	tools, err := mcpclient.FetchTools(ctx, mcpclient.FetchOptions{
		URL:               url,
		ServerType:        serverType,
		Headers:           jsonMapHeaderValues(headers),
		Variables:         mcpclient.ExtractTemplateVariables(variables),
		AuthPolicy:        policy,
		Timeout:           timeout,
		AllowPrivateHosts: server.MCPAllowPrivateHosts(),
		RequireHTTPS:      server.MCPDynamicAuthRequireHTTPS(),
		AllowedHosts:      server.MCPDynamicAuthAllowedHosts(),
	})
	if err != nil {
		return nil, err
	}
	return toolsAsMap(tools), nil
}

func prepareMCPAuthConfig(url string, existingPolicy *mcpclient.AuthPolicy, variables, headers entity.JSONMap) (mcpclient.AuthPolicy, error) {
	policy := mcpclient.AuthPolicy{
		Mode:         mcpclient.AuthModeStatic,
		TargetHeader: mcpclient.DefaultTargetHeader,
		Scheme:       mcpclient.AuthSchemePassthrough,
	}
	rawPolicy, hasPolicyKey := variables["auth_policy"]
	if hasPolicyKey && rawPolicy != nil {
		parsed, err := mcpclient.ParseAuthPolicy(variables)
		if err != nil {
			return mcpclient.AuthPolicy{}, err
		}
		policy = parsed
	} else if existingPolicy != nil {
		policy = *existingPolicy
		if policy.Mode == "" {
			policy.Mode = mcpclient.AuthModeStatic
		}
		if policy.TargetHeader == "" {
			policy.TargetHeader = mcpclient.DefaultTargetHeader
		}
		if policy.Scheme == "" {
			policy.Scheme = mcpclient.AuthSchemePassthrough
		}
	}

	if policy.Mode == mcpclient.AuthModeDynamic {
		if !server.MCPDynamicAuthEnabled() {
			return mcpclient.AuthPolicy{}, mcpclient.ErrMCPDynamicAuthDisabled
		}
		if err := mcpclient.ValidateDynamicServerURL(url, server.MCPDynamicAuthAllowedHosts(), server.MCPDynamicAuthRequireHTTPS()); err != nil {
			return mcpclient.AuthPolicy{}, err
		}
		purgeDynamicMCPStaticCredentials(variables, headers, policy.TargetHeader)
		variables["auth_policy"] = authPolicyAsJSONMap(policy)
	} else if hasPolicyKey && rawPolicy != nil {
		variables["auth_policy"] = authPolicyAsJSONMap(policy)
	}
	return policy, nil
}

func authPolicyAsJSONMap(policy mcpclient.AuthPolicy) map[string]interface{} {
	out := map[string]interface{}{
		"mode":          string(policy.Mode),
		"target_header": policy.TargetHeader,
		"scheme":        string(policy.Scheme),
	}
	if policy.AuthScope != "" {
		out["auth_scope"] = policy.AuthScope
	}
	return out
}

func purgeDynamicMCPStaticCredentials(variables, headers entity.JSONMap, targetHeader string) {
	if variables != nil {
		delete(variables, "authorization_token")
	}
	if headers != nil {
		for k := range headers {
			if strings.EqualFold(k, targetHeader) {
				delete(headers, k)
			}
		}
	}
}

func canPreserveExistingToolsOnDynamicToggle(
	ctx context.Context,
	req UpdateMCPServerRequest,
	serverURL, serverType string,
	oldServer *entity.MCPServer,
	newHeaders, newVariables entity.JSONMap,
	policy mcpclient.AuthPolicy,
	existingTools interface{},
) bool {
	if policy.Mode != mcpclient.AuthModeDynamic || mcpclient.HasRuntimeAuth(ctx) {
		return false
	}
	if strings.TrimSpace(oldServer.URL) != serverURL || oldServer.ServerType != serverType {
		return false
	}
	existingMap, ok := existingTools.(map[string]interface{})
	if !ok || len(existingMap) == 0 {
		return false
	}
	if _, hasHeadersReq := req["headers"]; hasHeadersReq {
		oldHeaders := jsonMapHeaderValues(oldServer.Headers)
		newHeaderVals := jsonMapHeaderValues(newHeaders)
		deleteHeaderCI(oldHeaders, policy.TargetHeader)
		deleteHeaderCI(newHeaderVals, policy.TargetHeader)
		deleteHeaderCI(oldHeaders, mcpclient.DefaultTargetHeader)
		deleteHeaderCI(newHeaderVals, mcpclient.DefaultTargetHeader)
		if !maps.Equal(oldHeaders, newHeaderVals) {
			return false
		}
	}
	oldVars := mcpclient.ExtractTemplateVariables(oldServer.Variables)
	newVars := mcpclient.ExtractTemplateVariables(newVariables)
	delete(oldVars, "authorization_token")
	delete(newVars, "authorization_token")
	return maps.Equal(oldVars, newVars)
}

func deleteHeaderCI(headers map[string]string, target string) {
	for k := range headers {
		if strings.EqualFold(k, target) {
			delete(headers, k)
		}
	}
}

const (
	maxImportedMCPToolsCount = 200
	maxImportedMCPToolsBytes = 512 * 1024
	maxImportedMCPToolName   = 128
)

func validateImportedMCPToolsSnapshot(raw interface{}) (map[string]interface{}, error) {
	rawMap, ok := raw.(map[string]interface{})
	if !ok || len(rawMap) == 0 {
		return nil, errors.New("dynamic MCP import without runtime header requires a non-empty 'tools' snapshot map")
	}
	if len(rawMap) > maxImportedMCPToolsCount {
		return nil, fmt.Errorf("imported 'tools' snapshot exceeds %d tools limit", maxImportedMCPToolsCount)
	}
	encoded, err := json.Marshal(rawMap)
	if err != nil {
		return nil, fmt.Errorf("invalid imported 'tools' snapshot: %w", err)
	}
	if len(encoded) > maxImportedMCPToolsBytes {
		return nil, fmt.Errorf("imported 'tools' snapshot exceeds %d bytes limit", maxImportedMCPToolsBytes)
	}
	for toolName, item := range rawMap {
		if strings.TrimSpace(toolName) == "" || len(toolName) > maxImportedMCPToolName {
			return nil, fmt.Errorf("invalid imported MCP tool name %q", toolName)
		}
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("imported MCP tool %q must be an object", toolName)
		}
		if rawSchema, hasSchema := itemMap["inputSchema"]; hasSchema && rawSchema != nil {
			schemaBytes, err := json.Marshal(rawSchema)
			if err != nil {
				return nil, fmt.Errorf("imported MCP tool %q has invalid inputSchema: %w", toolName, err)
			}
			var parsed jsonschema.Schema
			if err := json.Unmarshal(schemaBytes, &parsed); err != nil {
				return nil, fmt.Errorf("imported MCP tool %q inputSchema is invalid JSON Schema: %w", toolName, err)
			}
		}
	}
	return rawMap, nil
}

func jsonMapStringValues(values entity.JSONMap) map[string]string {
	out := map[string]string{}
	for key, value := range values {
		if text, ok := jsonValueString(value); ok {
			out[key] = text
		}
	}
	return out
}

func jsonMapHeaderValues(values entity.JSONMap) map[string]string {
	out := map[string]string{}
	for key, value := range values {
		if text, ok := value.(string); ok {
			out[key] = text
		}
	}
	return out
}

// MCPVariablesForResponse masks managed authentication while preserving tool metadata.
func MCPVariablesForResponse(values entity.JSONMap) entity.JSONMap {
	result := entity.JSONMap{}
	for key, value := range values {
		result[key] = value
	}
	if value, exists := result["authorization_token"]; exists {
		if token, ok := jsonValueString(value); ok && token != "" {
			result["authorization_token"] = maskedMCPSecret
		}
	}
	return result
}

// MCPHeadersForResponse masks all nonempty header values because custom headers
// can carry credentials under arbitrary names.
func MCPHeadersForResponse(values entity.JSONMap) entity.JSONMap {
	result := entity.JSONMap{}
	for key, value := range values {
		if text, ok := value.(string); ok && text != "" {
			value = maskedMCPSecret
		}
		result[key] = value
	}
	return result
}

func restoreMCPMaskedCredentials(server *entity.MCPServer, url string, headers, variables entity.JSONMap) error {
	if variables["authorization_token"] == maskedMCPSecret {
		if url != server.URL {
			return fmt.Errorf("%w: provide explicit credentials when changing the MCP URL", ErrMCPInvalidURL)
		}
		variables["authorization_token"] = server.Variables["authorization_token"]
	}
	for key, value := range headers {
		if value == maskedMCPSecret {
			if url != server.URL {
				return fmt.Errorf("%w: provide explicit headers when changing the MCP URL", ErrMCPInvalidURL)
			}
			headers[key] = server.Headers[key]
		}
	}
	return nil
}

// jsonValueString renders the scalar JSON values that can occur in an MCP
// variable map. Python's string.Template.safe_substitute stringifies these
// values before replacing a placeholder; the original values remain in the
// JSON map for persistence. Compound values are left unavailable because
// there is no stable header representation for them.
func jsonValueString(value interface{}) (string, bool) {
	switch value := value.(type) {
	case string:
		return value, true
	case json.Number:
		return value.String(), true
	case bool:
		if value {
			return "True", true
		}
		return "False", true
	case nil:
		return "None", true
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64), true
	case float32:
		return strconv.FormatFloat(float64(value), 'f', -1, 32), true
	case int:
		return strconv.Itoa(value), true
	case int8:
		return strconv.FormatInt(int64(value), 10), true
	case int16:
		return strconv.FormatInt(int64(value), 10), true
	case int32:
		return strconv.FormatInt(int64(value), 10), true
	case int64:
		return strconv.FormatInt(value, 10), true
	case uint:
		return strconv.FormatUint(uint64(value), 10), true
	case uint8:
		return strconv.FormatUint(uint64(value), 10), true
	case uint16:
		return strconv.FormatUint(uint64(value), 10), true
	case uint32:
		return strconv.FormatUint(uint64(value), 10), true
	case uint64:
		return strconv.FormatUint(value, 10), true
	default:
		return "", false
	}
}

// importedMCPHeaders validates and copies the header object from an imported
// config. Keeping a separate copy means adding the legacy token fallback
// cannot mutate the caller's decoded configuration, and a present empty map
// remains distinguishable from an omitted headers field.
func importedMCPHeaders(raw interface{}) (map[string]string, map[string]interface{}, bool) {
	headers := map[string]string{}
	values := map[string]interface{}{}

	copyHeader := func(key string, value interface{}) bool {
		text, ok := value.(string)
		if !ok {
			return false
		}
		headers[key] = text
		values[key] = value
		return true
	}

	switch raw := raw.(type) {
	case map[string]interface{}:
		for key, value := range raw {
			if !copyHeader(key, value) {
				return nil, nil, false
			}
		}
	default:
		return nil, nil, false
	}
	return headers, values, true
}

func (s *MCPService) GetMCPServer(ctx context.Context, mcpID string) (*entity.MCPServer, common.ErrorCode, error) {
	if err := permission.NewDatabaseChecker(dao.DB).CheckResource(ctx, permission.ResourceRef{Kind: permission.ResourceKindMCPServer, ID: mcpID}, permission.OperationRead); err != nil {
		code, normalized := permissionresponse.NormalizeHidden(err)
		return nil, code, normalized
	}
	server, err := s.mcpServerDAO.GetByID(ctx, dao.DB, mcpID)
	if err != nil {
		return nil, common.CodeServerError, fmt.Errorf("failed to get MCP server %s: %w", mcpID, err)
	}
	if server == nil {
		code, normalized := permissionresponse.NormalizeHidden(permission.ErrResourceNotFound)
		return nil, code, normalized
	}
	return server, common.CodeSuccess, nil
}

func (s *MCPService) ExportMCPServer(ctx context.Context, mcpID string) (*ExportMCPServerResponse, common.ErrorCode, error) {
	access, err := permission.NewDatabaseChecker(dao.DB).ResolveAccess(ctx, permission.ResourceRef{Kind: permission.ResourceKindMCPServer, ID: mcpID})
	if err != nil {
		code, normalized := permissionresponse.NormalizeHidden(err)
		return nil, code, normalized
	}
	if access.PermissionMask&permission.ResourcePermissionOwner == 0 {
		code, normalized := permissionresponse.NormalizeHidden(permission.ErrPermissionDenied)
		return nil, code, normalized
	}
	server, code, err := s.GetMCPServer(ctx, mcpID)
	if err != nil {
		return nil, code, err
	}
	return newExportMCPServerResponse(server), common.CodeSuccess, nil
}

// UpdateMCPServer updates an MCP server the caller can manage.
func (s *MCPService) UpdateMCPServer(ctx context.Context, mcpID string, req UpdateMCPServerRequest) (*entity.MCPServer, common.ErrorCode, error) {
	if err := permission.NewDatabaseChecker(dao.DB).CheckResource(ctx, permission.ResourceRef{Kind: permission.ResourceKindMCPServer, ID: mcpID}, permission.OperationUpdate); err != nil {
		code, normalized := permissionresponse.NormalizeHidden(err)
		return nil, code, normalized
	}
	server, err := s.mcpServerDAO.GetByID(ctx, dao.DB, mcpID)
	if err != nil {
		return nil, common.CodeServerError, fmt.Errorf("failed to get MCP server %s: %w", mcpID, err)
	}
	if server == nil {
		code, normalized := permissionresponse.NormalizeHidden(permission.ErrResourceNotFound)
		return nil, code, normalized
	}

	serverType := server.ServerType
	serverTypeProvided := false
	if value, ok, err := optionalString(req, "server_type"); err != nil {
		return nil, common.CodeDataError, err
	} else if ok {
		serverType = value
		serverTypeProvided = true
	}
	if serverTypeProvided && !isValidMCPServerType(serverType) {
		return nil, common.CodeDataError, errors.New("unsupported MCP server type")
	}

	serverName := server.Name
	serverNameProvided := false
	if value, ok, err := optionalString(req, "name"); err != nil {
		return nil, common.CodeDataError, err
	} else if ok {
		serverName = value
		serverNameProvided = true
	}
	if serverName != "" {
		if err := common.ValidateNameRunes(serverName, common.NameLimit255); err != nil {
			return nil, common.CodeDataError, err
		}
	}
	if serverNameProvided {
		available, err := common.NameAvailable(server.Name, serverName, func(candidate string) (bool, error) {
			return s.mcpServerDAO.ExistsByNameAndTenant(ctx, dao.DB, candidate, server.TenantID)
		})
		if err != nil {
			return nil, common.CodeServerError, err
		}
		if !available {
			return nil, common.CodeDataError, errors.New("duplicated MCP server name")
		}
	}

	serverURL := server.URL
	serverURLProvided := false
	if value, ok, err := optionalString(req, "url"); err != nil {
		return nil, common.CodeDataError, err
	} else if ok {
		serverURL = strings.TrimSpace(value)
		if serverURL == "" {
			return nil, common.CodeDataError, errors.New("invalid url")
		}
		serverURLProvided = true
	}
	if serverURL == "" {
		return nil, common.CodeDataError, errors.New("invalid url")
	}

	headers := MCPHeadersForResponse(server.Headers)
	if raw, ok := req["headers"]; ok {
		headers = safeJSONMap(raw)
	}
	if headers == nil {
		headers = entity.JSONMap{}
	}

	variables := MCPVariablesForResponse(server.Variables)
	if raw, ok := req["variables"]; ok {
		variables = safeJSONMap(raw)
	}
	if variables == nil {
		variables = entity.JSONMap{}
	}
	existingPolicy := mcpclient.ExtractAuthPolicy(server.Variables)
	policy, err := prepareMCPAuthConfig(serverURL, &existingPolicy, variables, headers)
	if err != nil {
		return nil, common.CodeDataError, err
	}
	if err := restoreMCPMaskedCredentials(server, serverURL, headers, variables); err != nil {
		return nil, common.CodeDataError, err
	}
	existingTools := server.Variables["tools"]
	delete(variables, "tools")
	needsRefresh := serverURLProvided || serverTypeProvided || headerOrVariablesChanged(req)
	if needsRefresh && canPreserveExistingToolsOnDynamicToggle(ctx, req, serverURL, serverType, server, headers, variables, policy, existingTools) {
		needsRefresh = false
	}
	if needsRefresh {
		timeoutSeconds, err := optionalFloat64(req, "timeout", defaultMCPFetchTimeoutSec)
		if err != nil {
			return nil, common.CodeDataError, err
		}
		tools, err := fetchMCPTools(ctx, serverURL, serverType, headers, variables, timeoutSeconds)
		if err != nil {
			return nil, common.CodeDataError, err
		}
		variables["tools"] = tools
	} else if existingTools != nil {
		variables["tools"] = existingTools
	}

	updates := map[string]interface{}{
		"id":        mcpID,
		"tenant_id": server.TenantID,
		"headers":   headers,
		"variables": variables,
	}
	if serverNameProvided {
		updates["name"] = serverName
	}
	if serverURLProvided {
		updates["url"] = serverURL
	}
	if serverTypeProvided {
		updates["server_type"] = serverType
	}
	if raw, ok := req["description"]; ok {
		description, err := optionalNullableString(raw, "description")
		if err != nil {
			return nil, common.CodeDataError, err
		}
		updates["description"] = description
	}

	if _, err = s.mcpServerDAO.UpdateMCPServer(ctx, dao.DB, mcpID, server.TenantID, updates); err != nil {
		return nil, common.CodeServerError, err
	}

	updatedServer, err := s.mcpServerDAO.GetByID(ctx, dao.DB, mcpID)
	if err != nil {
		return nil, common.CodeServerError, fmt.Errorf("failed to fetch updated MCP server %s: %w", mcpID, err)
	}
	if updatedServer == nil {
		code, normalized := permissionresponse.NormalizeHidden(permission.ErrResourceNotFound)
		return nil, code, normalized
	}
	return updatedServer, common.CodeSuccess, nil
}

func headerOrVariablesChanged(req UpdateMCPServerRequest) bool {
	if _, ok := req["headers"]; ok {
		return true
	}
	if _, ok := req["variables"]; ok {
		return true
	}
	return false
}

// ListMCPServers lists usable MCP servers, optionally scoped to a tenant.
func (s *MCPService) ListMCPServers(ctx context.Context, requestedTenantID, accessUserID string, ids []string, keywords string, page, pageSize int, orderby string, desc bool) (*ListMCPServersResponse, common.ErrorCode, error) {
	tenantID := strings.TrimSpace(requestedTenantID)
	if tenantID == "" && strings.TrimSpace(accessUserID) != "" {
		var err error
		tenantID, err = requireCurrentTenantID(ctx)
		if errors.Is(err, permission.ErrMembershipNotFound) {
			return &ListMCPServersResponse{MCPServers: []*MCPServerListItem{}}, common.CodeSuccess, nil
		}
		if err != nil {
			code, normalized := permissionresponse.NormalizeHidden(err)
			return nil, code, normalized
		}
	}
	if tenantID != "" {
		if err := permission.NewDatabaseChecker(dao.DB).CheckTenant(ctx, tenantID, permission.TenantMember); err != nil {
			code, normalized := permissionresponse.NormalizeHidden(err)
			return nil, code, normalized
		}
	}

	checker := permission.NewDatabaseChecker(dao.DB)
	queryScope, err := queryScopeForAccessUser(ctx, checker, permission.ScopeQuery{
		TenantID:  tenantID,
		Kind:      permission.ResourceKindMCPServer,
		Operation: permission.OperationUse,
	}, accessUserID)
	if err != nil {
		code, normalized := permissionresponse.NormalizeHidden(err)
		return nil, code, normalized
	}
	servers, total, err := s.mcpServerDAO.ListMCPServers(ctx, dao.DB, tenantID, ids, keywords, orderby, desc, page, pageSize, func(query *gorm.DB) *gorm.DB {
		return queryScope.Apply(query)
	})
	if err != nil {
		var orderbyErr *dao.InvalidMCPServerOrderByError
		if errors.As(err, &orderbyErr) {
			return nil, common.CodeExceptionError, err
		}
		return nil, common.CodeServerError, err
	}

	permissionMasks := make(map[string]int32)
	for offset := 0; offset < len(servers); offset += mcpPermissionBatchSize {
		end := min(offset+mcpPermissionBatchSize, len(servers))
		refs := make([]permission.ResourceRef, 0, end-offset)
		for _, server := range servers[offset:end] {
			refs = append(refs, permission.ResourceRef{Kind: permission.ResourceKindMCPServer, ID: server.ID})
		}
		accesses, err := checker.ResolveAccesses(ctx, refs)
		if err != nil {
			code, normalized := permissionresponse.NormalizeHidden(err)
			return nil, code, normalized
		}
		for _, ref := range refs {
			access, ok := accesses[ref]
			if !ok || !access.Allows(permission.OperationUse) {
				continue
			}
			permissionMasks[ref.ID] = access.PermissionMask
		}
	}
	items := make([]*MCPServerListItem, 0, len(servers))
	for _, server := range servers {
		permissionMask, ok := permissionMasks[server.ID]
		if !ok {
			continue
		}
		variables := server.Variables
		if variables == nil {
			variables = entity.JSONMap{}
		}
		nickname := ""
		if server.Nickname != nil {
			nickname = *server.Nickname
		}
		items = append(items, &MCPServerListItem{
			ID:                 server.ID,
			UserID:             server.UserID,
			TenantID:           server.TenantID,
			Nickname:           nickname,
			Name:               server.Name,
			ServerType:         server.ServerType,
			URL:                server.URL,
			Description:        server.Description,
			Variables:          MCPVariablesForResponse(variables),
			CreateDate:         formatMCPServerDate(server.CreateDate),
			UpdateDate:         formatMCPServerDate(server.UpdateDate),
			OperatorPermission: permissionMask,
		})
	}

	return &ListMCPServersResponse{
		MCPServers: items,
		Total:      total,
	}, common.CodeSuccess, nil
}

// DeleteMCPServer deletes an MCP server the caller can manage.
func (s *MCPService) DeleteMCPServer(ctx context.Context, mcpID string) (bool, common.ErrorCode, error) {
	if err := permission.NewDatabaseChecker(dao.DB).CheckResource(ctx, permission.ResourceRef{Kind: permission.ResourceKindMCPServer, ID: mcpID}, permission.OperationDelete); err != nil {
		code, normalized := permissionresponse.NormalizeHidden(err)
		return false, code, normalized
	}
	server, err := s.mcpServerDAO.GetByID(ctx, dao.DB, mcpID)
	if err != nil {
		return false, common.CodeServerError, fmt.Errorf("failed to get MCP server %s: %w", mcpID, err)
	}
	if server == nil {
		code, normalized := permissionresponse.NormalizeHidden(permission.ErrResourceNotFound)
		return false, code, normalized
	}

	deleted, err := s.mcpServerDAO.DeleteMCPServer(ctx, dao.DB, mcpID, server.TenantID)
	if err != nil {
		return false, common.CodeServerError, err
	}
	if !deleted {
		code, normalized := permissionresponse.NormalizeHidden(permission.ErrResourceNotFound)
		return false, code, normalized
	}

	return true, common.CodeSuccess, nil
}
func isValidMCPServerType(serverType string) bool {
	return serverType == mcpServerTypeSSE || serverType == mcpServerTypeStreamableHTTP
}

func optionalString(req UpdateMCPServerRequest, key string) (string, bool, error) {
	raw, ok := req[key]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return "", false, nil
	}

	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", true, fmt.Errorf("%s must be a string", key)
	}
	return value, true, nil
}

func optionalNullableString(raw json.RawMessage, key string) (*string, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, nil
	}

	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, fmt.Errorf("%s must be a string", key)
	}
	return &value, nil
}

func safeJSONMap(raw json.RawMessage) entity.JSONMap {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return entity.JSONMap{}
	}

	var value map[string]interface{}
	if err := json.Unmarshal(raw, &value); err == nil && value != nil {
		return value
	}

	var textValue string
	if err := json.Unmarshal(raw, &textValue); err != nil || textValue == "" {
		return entity.JSONMap{}
	}

	if err := json.Unmarshal([]byte(textValue), &value); err != nil || value == nil {
		return entity.JSONMap{}
	}
	return value
}

// ---------- import + test (this PR's additions) ----------

// Sentinel errors mapped by the handler to Python's response codes for the
// import / test endpoints. Per-server CRUD errors stay inside CreateMCPServer.
var (
	ErrMCPInvalidType = errors.New("unsupported MCP server type")
	ErrMCPInvalidName = errors.New("invalid MCP name")
	ErrMCPInvalidURL  = errors.New("invalid url")
	ErrMCPTestFailed  = errors.New("MCP test failed")
)

// ImportResult is a single per-server outcome in the bulk import response,
// matching the shape returned by Python's import_multiple.
type ImportResult struct {
	Server  string `json:"server"`
	Success bool   `json:"success"`
	Action  string `json:"action,omitempty"`
	ID      string `json:"id,omitempty"`
	NewName string `json:"new_name,omitempty"`
	Message string `json:"message,omitempty"`
}

// ImportServers bulk-imports MCP servers from a {"mcpServers": {name: config}} map.
func (s *MCPService) ImportServers(ctx context.Context, servers map[string]map[string]interface{}, timeoutSeconds float64) ([]ImportResult, error) {
	userID := permission.UserIDFromContext(ctx)
	if userID == "" {
		return nil, permission.ErrUnauthenticated
	}
	tenantID, err := requireCurrentTenantID(ctx)
	if err != nil {
		_, normalized := permissionresponse.Normalize(err)
		return nil, normalized
	}
	if err := permission.NewDatabaseChecker(dao.DB).CheckFeature(ctx, "mcp", permission.ActionWrite); err != nil {
		_, normalized := permissionresponse.Normalize(err)
		return nil, normalized
	}
	if timeoutSeconds <= 0 {
		timeoutSeconds = defaultMCPFetchTimeoutSec
	}
	timeout := time.Duration(timeoutSeconds * float64(time.Second))

	results := make([]ImportResult, 0, len(servers))
	for serverName, config := range servers {
		url, hasURL := config["url"].(string)
		stype, hasType := config["type"].(string)
		if !hasType || !hasURL {
			results = append(results, ImportResult{Server: serverName, Success: false, Message: "Missing required fields (type or url)"})
			continue
		}
		if err := common.ValidateNameRunes(serverName, common.NameLimit255); err != nil {
			results = append(results, ImportResult{Server: serverName, Success: false, Message: err.Error()})
			continue
		}
		if !isValidMCPServerType(stype) {
			results = append(results, ImportResult{Server: serverName, Success: false, Message: "Unsupported MCP server type."})
			continue
		}

		baseName := serverName
		newName, err := s.nextAvailableMCPName(ctx, baseName, tenantID)
		if err != nil {
			return nil, err
		}

		variables := map[string]interface{}{}
		for k, v := range config {
			if k == "type" || k == "url" || k == "headers" {
				continue
			}
			variables[k] = v
		}
		rawImportedTools := config["tools"]
		delete(variables, "tools")

		// Headers can be provided either as a top-level "headers" map
		// (preferred — matches the Python import shape) or as a flat
		// "authorization_token" string at the entry root. Both go to the
		// MCP client for tool discovery and to the persisted record so
		// configs that depend on custom auth headers survive the round
		// trip.
		headers := map[string]string{}
		headerVals := map[string]interface{}{}
		rawHeaders, headersProvided := config["headers"]
		if headersProvided {
			var ok bool
			headers, headerVals, ok = importedMCPHeaders(rawHeaders)
			if !ok {
				results = append(results, ImportResult{Server: baseName, Success: false, Message: "MCP headers must be a string-to-string object."})
				continue
			}
		}
		if token, exists := config["authorization_token"]; exists {
			if _, ok := token.(string); !ok {
				results = append(results, ImportResult{Server: baseName, Success: false, Message: "authorization_token must be a string."})
				continue
			}
		}
		if token, ok := config["authorization_token"].(string); ok && strings.TrimSpace(token) != "" {
			// An explicit header map is the complete request configuration,
			// including {}. Retain the token as a variable for explicit
			// placeholders, but only add the legacy fallback header when the
			// import omitted headers altogether.
			if !headersProvided {
				headers["Authorization"] = "Bearer ${authorization_token}"
				headerVals["Authorization"] = "Bearer ${authorization_token}"
			}
		}
		policy, policyErr := prepareMCPAuthConfig(url, nil, entity.JSONMap(variables), entity.JSONMap(headerVals))
		if policyErr != nil {
			results = append(results, ImportResult{Server: baseName, Success: false, Message: policyErr.Error()})
			continue
		}
		if policy.Mode == mcpclient.AuthModeDynamic {
			deleteHeaderCI(headers, policy.TargetHeader)
		}
		stringVars := mcpclient.ExtractTemplateVariables(entity.JSONMap(variables))

		if policy.Mode == mcpclient.AuthModeDynamic && !mcpclient.HasRuntimeAuth(ctx) {
			validatedTools, snapErr := validateImportedMCPToolsSnapshot(rawImportedTools)
			if snapErr != nil {
				results = append(results, ImportResult{Server: baseName, Success: false, Message: snapErr.Error()})
				continue
			}
			variables["tools"] = validatedTools
		} else {
			mcpCtx, cancel := context.WithTimeout(ctx, timeout)
			tools, fetchErr := mcpclient.FetchTools(mcpCtx, mcpclient.FetchOptions{
				URL:               url,
				ServerType:        stype,
				Headers:           headers,
				Variables:         stringVars,
				AuthPolicy:        policy,
				Timeout:           timeout,
				AllowPrivateHosts: server.MCPAllowPrivateHosts(),
				RequireHTTPS:      server.MCPDynamicAuthRequireHTTPS(),
				AllowedHosts:      server.MCPDynamicAuthAllowedHosts(),
			})
			cancel()
			if fetchErr != nil {
				results = append(results, ImportResult{Server: baseName, Success: false, Message: fetchErr.Error()})
				continue
			}
			variables["tools"] = toolsAsMap(tools)
		}

		server := &entity.MCPServer{
			ID:         common.GenerateUUID(),
			UserID:     userID,
			TenantID:   tenantID,
			Name:       newName,
			URL:        url,
			ServerType: stype,
			Variables:  entity.JSONMap(variables),
			Headers:    entity.JSONMap(headerVals),
		}
		if err = dao.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := s.mcpServerDAO.CreateMCPServer(ctx, tx, server); err != nil {
				return err
			}
			return permission.NewDatabaseChecker(tx).GrantResourceOwner(ctx, permission.ResourceRef{Kind: permission.ResourceKindMCPServer, ID: server.ID})
		}); err != nil {
			results = append(results, ImportResult{Server: serverName, Success: false, Message: "Failed to create MCP server."})
			continue
		}

		result := ImportResult{Server: serverName, Success: true, Action: "created", ID: server.ID, NewName: newName}
		if newName != baseName {
			result.Message = fmt.Sprintf("Renamed from '%s' to '%s' avoid duplication", baseName, newName)
		}
		results = append(results, result)
	}
	return results, nil
}

func (s *MCPService) nextAvailableMCPName(ctx context.Context, base, tenantID string) (string, error) {
	return common.UniqueName(base, common.NameLimit255, func(candidate string) (bool, error) {
		return s.mcpServerDAO.ExistsByNameAndTenant(ctx, dao.DB, candidate, tenantID)
	})
}

// TestServerRequest previews unsaved connection settings. A masked token is
// resolved from the tenant-owned server identified by the request path.
type TestServerRequest struct {
	URL        string                 `json:"url"`
	ServerType string                 `json:"server_type"`
	Headers    map[string]interface{} `json:"headers,omitempty"`
	Variables  map[string]interface{} `json:"variables,omitempty"`
	Timeout    float64                `json:"timeout,omitempty"`
}

// TestServer opens a live MCP session and returns the tools the server advertises.
func (s *MCPService) TestServer(ctx context.Context, mcpID string, req *TestServerRequest) ([]map[string]interface{}, error) {
	if req == nil || req.URL == "" {
		return nil, fmt.Errorf("%w: Invalid MCP url", ErrMCPInvalidURL)
	}
	if !isValidMCPServerType(req.ServerType) {
		return nil, ErrMCPInvalidType
	}
	if mcpID != mcpServerPreviewID {
		if err := permission.NewDatabaseChecker(dao.DB).CheckResource(ctx, permission.ResourceRef{Kind: permission.ResourceKindMCPServer, ID: mcpID}, permission.OperationUpdate); err != nil {
			_, normalized := permissionresponse.NormalizeHidden(err)
			return nil, normalized
		}
	}
	preview := *req
	preview.Variables = maps.Clone(req.Variables)
	if preview.Variables == nil {
		preview.Variables = map[string]interface{}{}
	}
	preview.Headers = maps.Clone(req.Headers)
	if preview.Headers == nil {
		preview.Headers = map[string]interface{}{}
	}
	req = &preview

	policy, policyErr := prepareMCPAuthConfig(req.URL, nil, entity.JSONMap(req.Variables), entity.JSONMap(req.Headers))
	if policyErr != nil {
		return nil, policyErr
	}

	hasMask := req.Variables["authorization_token"] == maskedMCPSecret
	for _, value := range req.Headers {
		hasMask = hasMask || value == maskedMCPSecret
	}
	if hasMask {
		srv, err := s.mcpServerDAO.GetByID(ctx, dao.DB, mcpID)
		if err != nil {
			return nil, err
		}
		if srv == nil {
			return nil, permission.ErrResourceNotFound
		}
		if policy.Mode == mcpclient.AuthModeDynamic {
			purgeDynamicMCPStaticCredentials(entity.JSONMap(req.Variables), entity.JSONMap(req.Headers), policy.TargetHeader)
		}
		if err := restoreMCPMaskedCredentials(srv, req.URL, req.Headers, req.Variables); err != nil {
			return nil, err
		}
	}

	// Run the SSRF guard up front so URL-shape failures (disallowed
	// scheme, missing host, non-public address) surface as
	// ErrMCPInvalidURL data errors instead of being swallowed inside the
	// generic FetchTools error and re-classified by the handler as a 500.
	// FetchTools repeats the check internally; the second call is cheap.
	if _, _, err := mcpclient.AssertMCPURLSafe(req.URL, server.MCPAllowPrivateHosts()); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMCPInvalidURL, err)
	}

	timeoutSec := req.Timeout
	if timeoutSec <= 0 {
		timeoutSec = defaultMCPFetchTimeoutSec
	}
	timeout := time.Duration(timeoutSec * float64(time.Second))

	headers := map[string]string{}
	for k, v := range req.Headers {
		if sv, ok := v.(string); ok {
			headers[k] = sv
		}
	}
	vars := mcpclient.ExtractTemplateVariables(entity.JSONMap(req.Variables))

	mcpCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	tools, err := mcpclient.FetchTools(mcpCtx, mcpclient.FetchOptions{
		URL:               req.URL,
		ServerType:        req.ServerType,
		Headers:           headers,
		Variables:         vars,
		AuthPolicy:        policy,
		Timeout:           timeout,
		AllowPrivateHosts: server.MCPAllowPrivateHosts(),
		RequireHTTPS:      server.MCPDynamicAuthRequireHTTPS(),
		AllowedHosts:      server.MCPDynamicAuthAllowedHosts(),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: Test MCP error (id=%s): %w", ErrMCPTestFailed, mcpID, err)
	}

	out := make([]map[string]interface{}, 0, len(tools))
	for _, t := range tools {
		raw := t.Raw
		if raw == nil {
			raw = map[string]interface{}{"name": t.Name}
			if t.Description != "" {
				raw["description"] = t.Description
			}
			if t.InputSchema != nil {
				raw["inputSchema"] = t.InputSchema
			}
		}
		raw["enabled"] = true
		out = append(out, raw)
	}
	return out, nil
}

func toolsAsMap(tools []mcpclient.Tool) map[string]interface{} {
	m := map[string]interface{}{}
	for _, t := range tools {
		if t.Raw != nil {
			m[t.Name] = t.Raw
			continue
		}
		entry := map[string]interface{}{"name": t.Name}
		if t.Description != "" {
			entry["description"] = t.Description
		}
		if t.InputSchema != nil {
			entry["inputSchema"] = t.InputSchema
		}
		m[t.Name] = entry
	}
	return m
}

func formatMCPServerDate(date *time.Time) *string {
	if date == nil {
		return nil
	}
	formatted := date.Format(mcpServerDateFormat)
	return &formatted
}
