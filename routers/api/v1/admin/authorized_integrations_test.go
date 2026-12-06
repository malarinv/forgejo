// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package admin

import (
	"testing"

	"forgejo.org/models/auth"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildActionsLocalClaimRules(t *testing.T) {
	rules, err := buildActionsLocalClaimRules(
		42,
		7,
		".forgejo/workflows/build.yaml",
		"refs/heads/development",
		[]string{"push"},
	)
	require.NoError(t, err)
	require.Len(t, rules.Rules, 5)

	assert.Equal(t, auth.ClaimRule{
		Claim:      "repository_id",
		Comparison: auth.ClaimEqual,
		Value:      "42",
	}, rules.Rules[0])
	assert.Equal(t, auth.ClaimRule{
		Claim:      "repository_owner_id",
		Comparison: auth.ClaimEqual,
		Value:      "7",
	}, rules.Rules[1])
	assert.Equal(t, auth.ClaimRule{
		Claim:      "workflow",
		Comparison: auth.ClaimGlob,
		Value:      ".forgejo/workflows/build.yaml",
	}, rules.Rules[2])
	assert.Equal(t, auth.ClaimRule{
		Claim:      "ref",
		Comparison: auth.ClaimGlob,
		Value:      "refs/heads/development",
	}, rules.Rules[3])
	assert.Equal(t, auth.ClaimRule{
		Claim:      "event_name",
		Comparison: auth.ClaimIn,
		Values:     []string{"push"},
	}, rules.Rules[4])

	_, err = buildActionsLocalClaimRules(42, 7, "[invalid", "", nil)
	assert.Error(t, err)
}

func TestParseAccessTokenScopes(t *testing.T) {
	scope, err := parseAccessTokenScopes([]string{"read:repository", "read:package"})
	require.NoError(t, err)
	assert.NotEmpty(t, string(scope))

	_, err = parseAccessTokenScopes(nil)
	assert.Error(t, err)
}
