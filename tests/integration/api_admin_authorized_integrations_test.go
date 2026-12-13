// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"fmt"
	"net/http"
	"testing"

	auth_model "forgejo.org/models/auth"
	"forgejo.org/tests"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIAdminUserAuthorizedIntegrations(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	adminToken := getUserToken(t, "user1", auth_model.AccessTokenScopeWriteAdmin)
	baseURL := "/api/v1/admin/users/user2/authorized-integrations"

	createBody := map[string]any{
		"name":               "registry-push:user2/repo1",
		"description":        "managed-by=backstage component=default/example",
		"source_repo":        "user2/repo1",
		"workflow":           "build.yaml",
		"ref":                "refs/heads/development",
		"events":             []string{"push"},
		"scopes":             []string{"read:package", "write:package"},
		"resource_all_repos": true,
	}

	req := NewRequestWithJSON(t, "POST", baseURL, createBody).AddTokenAuth(adminToken)
	res := MakeRequest(t, req, http.StatusCreated)

	var created struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		Audience string `json:"audience"`
		UserID   int64  `json:"user_id"`
	}
	DecodeJSON(t, res, &created)
	assert.NotZero(t, created.ID)
	assert.Equal(t, createBody["name"], created.Name)
	assert.NotEmpty(t, created.Audience)

	t.Run("List", func(t *testing.T) {
		req := NewRequest(t, "GET", baseURL).AddTokenAuth(adminToken)
		res := MakeRequest(t, req, http.StatusOK)

		var list []struct {
			ID       int64  `json:"id"`
			Audience string `json:"audience"`
		}
		DecodeJSON(t, res, &list)
		require.Len(t, list, 1)
		assert.Equal(t, created.ID, list[0].ID)
		assert.Equal(t, created.Audience, list[0].Audience)
	})

	t.Run("Update", func(t *testing.T) {
		updateBody := map[string]any{
			"name":        "registry-push:user2/repo1",
			"source_repo": "user2/repo1",
			"workflow":    "release.yaml",
			"ref":         "refs/heads/development",
			"events":      []string{"push"},
			"scopes":      []string{"read:package", "write:package"},
		}
		req := NewRequestWithJSON(t, "PATCH", fmt.Sprintf("%s/%d", baseURL, created.ID), updateBody).
			AddTokenAuth(adminToken)
		res := MakeRequest(t, req, http.StatusOK)

		var updated struct {
			Audience   string         `json:"audience"`
			ClaimRules map[string]any `json:"claim_rules"`
		}
		DecodeJSON(t, res, &updated)
		assert.Equal(t, created.Audience, updated.Audience)
		rules, ok := updated.ClaimRules["rules"].([]any)
		require.True(t, ok)
		require.Len(t, rules, 5)
		workflowRule, ok := rules[2].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "workflow", workflowRule["claim"])
		assert.Equal(t, "release.yaml", workflowRule["value"])
	})

	t.Run("Delete", func(t *testing.T) {
		req := NewRequest(t, "DELETE", fmt.Sprintf("%s/%d", baseURL, created.ID)).
			AddTokenAuth(adminToken)
		MakeRequest(t, req, http.StatusNoContent)

		req = NewRequest(t, "GET", baseURL).AddTokenAuth(adminToken)
		res := MakeRequest(t, req, http.StatusOK)
		var list []any
		DecodeJSON(t, res, &list)
		assert.Empty(t, list)
	})

	t.Run("RequiresSiteAdmin", func(t *testing.T) {
		userToken := getUserToken(t, "user2", auth_model.AccessTokenScopeReadUser)
		req := NewRequestWithJSON(t, "POST", baseURL, createBody).AddTokenAuth(userToken)
		MakeRequest(t, req, http.StatusForbidden)
	})
}
