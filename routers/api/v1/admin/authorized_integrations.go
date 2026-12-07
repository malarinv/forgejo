// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package admin

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"forgejo.org/models/auth"
	"forgejo.org/models/db"
	org_model "forgejo.org/models/organization"
	repo_model "forgejo.org/models/repo"
	"forgejo.org/modules/optional"
	"forgejo.org/modules/util"
	"forgejo.org/modules/web"
	"forgejo.org/services/context"

	"github.com/gobwas/glob"
)

const actionsLocalIssuer = "urn:forgejo:authorized-integrations:actions"

// AuthorizedIntegrationOption defines the payload for creating or updating an org-level Actions Local Authorized Integration.
type AuthorizedIntegrationOption struct {
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	SourceRepo       string   `json:"source_repo"`
	Workflow         string   `json:"workflow"`
	Ref              string   `json:"ref"`
	Events           []string `json:"events"`
	Scopes           []string `json:"scopes"`
	ResourceAllRepos *bool    `json:"resource_all_repos"`
}

// AuthorizedIntegrationResponse is the API representation of an AuthorizedIntegration.
type AuthorizedIntegrationResponse struct {
	ID               int64            `json:"id"`
	UserID           int64            `json:"user_id"`
	Name             string           `json:"name"`
	Description      string           `json:"description"`
	UI               string           `json:"ui"`
	Issuer           string           `json:"issuer"`
	Audience         string           `json:"audience"`
	ResourceAllRepos bool             `json:"resource_all_repos"`
	Scopes           []string         `json:"scopes"`
	ClaimRules       *auth.ClaimRules `json:"claim_rules"`
}

func toAuthorizedIntegrationResponse(ai *auth.AuthorizedIntegration) AuthorizedIntegrationResponse {
	var scopes []string
	if raw := strings.TrimSpace(string(ai.Scope)); raw != "" {
		for _, s := range strings.Split(raw, ",") {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				scopes = append(scopes, trimmed)
			}
		}
	}
	return AuthorizedIntegrationResponse{
		ID:               ai.ID,
		UserID:           ai.UserID,
		Name:             ai.Name,
		Description:      ai.Description,
		UI:               string(ai.UI),
		Issuer:           ai.Issuer,
		Audience:         ai.Audience,
		ResourceAllRepos: ai.ResourceAllRepos,
		Scopes:           scopes,
		ClaimRules:       ai.ClaimRules,
	}
}

func buildActionsLocalClaimRules(
	sourceRepoID, sourceOwnerID int64,
	workflow, gitRef string,
	events []string,
) (*auth.ClaimRules, error) {
	rules := []auth.ClaimRule{
		{
			Claim:      "repository_id",
			Comparison: auth.ClaimEqual,
			Value:      fmt.Sprintf("%d", sourceRepoID),
		},
		{
			Claim:      "repository_owner_id",
			Comparison: auth.ClaimEqual,
			Value:      fmt.Sprintf("%d", sourceOwnerID),
		},
	}

	if workflow != "" {
		if _, err := glob.Compile(workflow); err != nil {
			return nil, fmt.Errorf("invalid workflow glob: %w", err)
		}
		rules = append(rules, auth.ClaimRule{
			Claim:      "workflow",
			Comparison: auth.ClaimGlob,
			Value:      workflow,
		})
	}
	if gitRef != "" {
		if _, err := glob.Compile(gitRef); err != nil {
			return nil, fmt.Errorf("invalid ref glob: %w", err)
		}
		rules = append(rules, auth.ClaimRule{
			Claim:      "ref",
			Comparison: auth.ClaimGlob,
			Value:      gitRef,
		})
	}
	if len(events) > 0 {
		rules = append(rules, auth.ClaimRule{
			Claim:      "event_name",
			Comparison: auth.ClaimIn,
			Values:     events,
		})
	}

	return &auth.ClaimRules{Rules: rules}, nil
}

func parseAccessTokenScopes(scopes []string) (auth.AccessTokenScope, error) {
	if len(scopes) == 0 {
		return "", errors.New("at least one scope is required")
	}
	raw := auth.AccessTokenScope(strings.Join(scopes, ","))
	normalized, err := raw.Normalize()
	if err != nil {
		return "", fmt.Errorf("invalid scopes: %w", err)
	}
	return normalized, nil
}

func resolveSourceRepo(ctx *context.APIContext, sourceRepo string) (*repo_model.Repository, error) {
	owner, name, ok := strings.Cut(strings.TrimSpace(sourceRepo), "/")
	if !ok || owner == "" || name == "" {
		return nil, errors.New("source_repo must be in 'owner/repo' format")
	}
	return repo_model.GetRepositoryByOwnerAndName(ctx, owner, name)
}

func getOrgByNameParam(ctx *context.APIContext) (*org_model.Organization, bool) {
	orgName := ctx.Params("org")
	org, err := org_model.GetOrgByName(ctx, orgName)
	if err != nil {
		if org_model.IsErrOrgNotExist(err) {
			ctx.NotFound()
		} else {
			ctx.Error(http.StatusInternalServerError, "GetOrgByName", err)
		}
		return nil, false
	}
	return org, true
}

// ListOrgAuthorizedIntegrations lists all Authorized Integrations for an organization (site-admin only).
func ListOrgAuthorizedIntegrations(ctx *context.APIContext) {
	org, ok := getOrgByNameParam(ctx)
	if !ok {
		return
	}
	list, err := db.Find[auth.AuthorizedIntegration](ctx, auth.ListAuthorizedIntegrationOptions{
		UserID: optional.Some(org.ID),
	})
	if err != nil {
		ctx.Error(http.StatusInternalServerError, "db.Find", err)
		return
	}
	res := make([]AuthorizedIntegrationResponse, 0, len(list))
	for _, ai := range list {
		res = append(res, toAuthorizedIntegrationResponse(ai))
	}
	ctx.JSON(http.StatusOK, res)
}

// CreateOrgAuthorizedIntegration creates a Forgejo Actions (Local) Authorized Integration for an organization (site-admin only).
func CreateOrgAuthorizedIntegration(ctx *context.APIContext) {
	org, ok := getOrgByNameParam(ctx)
	if !ok {
		return
	}
	opt := web.GetForm(ctx).(*AuthorizedIntegrationOption)
	if strings.TrimSpace(opt.Name) == "" {
		ctx.Error(http.StatusUnprocessableEntity, "validation", "name is required")
		return
	}
	repo, err := resolveSourceRepo(ctx, opt.SourceRepo)
	if err != nil {
		ctx.Error(http.StatusUnprocessableEntity, "resolveSourceRepo", err)
		return
	}
	rules, err := buildActionsLocalClaimRules(repo.ID, repo.OwnerID, opt.Workflow, opt.Ref, opt.Events)
	if err != nil {
		ctx.Error(http.StatusUnprocessableEntity, "buildActionsLocalClaimRules", err)
		return
	}
	scope, err := parseAccessTokenScopes(opt.Scopes)
	if err != nil {
		ctx.Error(http.StatusUnprocessableEntity, "parseAccessTokenScopes", err)
		return
	}

	allRepos := true
	if opt.ResourceAllRepos != nil {
		allRepos = *opt.ResourceAllRepos
	}

	ai := &auth.AuthorizedIntegration{
		UserID:           org.ID,
		Scope:            scope,
		ResourceAllRepos: allRepos,
		Name:             strings.TrimSpace(opt.Name),
		Description:      opt.Description,
		UI:               auth.AuthorizedIntegrationUIForgejoActionsLocal,
		Issuer:           actionsLocalIssuer,
		ClaimRules:       rules,
	}
	if err := auth.InsertAuthorizedIntegration(ctx, ai); err != nil {
		ctx.Error(http.StatusInternalServerError, "InsertAuthorizedIntegration", err)
		return
	}
	ctx.JSON(http.StatusCreated, toAuthorizedIntegrationResponse(ai))
}

// EditOrgAuthorizedIntegration updates an org-level Authorized Integration (site-admin only).
func EditOrgAuthorizedIntegration(ctx *context.APIContext) {
	org, ok := getOrgByNameParam(ctx)
	if !ok {
		return
	}
	id := ctx.ParamsInt64(":id")
	ai, err := auth.GetAuthorizedIntegrationByUI(ctx, org.ID, auth.AuthorizedIntegrationUIForgejoActionsLocal, id)
	if err != nil {
		if errors.Is(err, util.ErrNotExist) {
			ctx.NotFound()
		} else {
			ctx.Error(http.StatusInternalServerError, "GetAuthorizedIntegrationByID", err)
		}
		return
	}

	opt := web.GetForm(ctx).(*AuthorizedIntegrationOption)
	if strings.TrimSpace(opt.Name) != "" {
		ai.Name = strings.TrimSpace(opt.Name)
	}
	if opt.Description != "" {
		ai.Description = opt.Description
	}
	if opt.ResourceAllRepos != nil {
		ai.ResourceAllRepos = *opt.ResourceAllRepos
	}
	if len(opt.Scopes) > 0 {
		scope, err := parseAccessTokenScopes(opt.Scopes)
		if err != nil {
			ctx.Error(http.StatusUnprocessableEntity, "parseAccessTokenScopes", err)
			return
		}
		ai.Scope = scope
	}
	if strings.TrimSpace(opt.SourceRepo) != "" {
		repo, err := resolveSourceRepo(ctx, opt.SourceRepo)
		if err != nil {
			ctx.Error(http.StatusUnprocessableEntity, "resolveSourceRepo", err)
			return
		}
		rules, err := buildActionsLocalClaimRules(repo.ID, repo.OwnerID, opt.Workflow, opt.Ref, opt.Events)
		if err != nil {
			ctx.Error(http.StatusUnprocessableEntity, "buildActionsLocalClaimRules", err)
			return
		}
		ai.ClaimRules = rules
		ai.Issuer = actionsLocalIssuer
		ai.UI = auth.AuthorizedIntegrationUIForgejoActionsLocal
	}

	if err := auth.UpdateAuthorizedIntegration(ctx, ai); err != nil {
		ctx.Error(http.StatusInternalServerError, "UpdateAuthorizedIntegration", err)
		return
	}
	ctx.JSON(http.StatusOK, toAuthorizedIntegrationResponse(ai))
}

// DeleteOrgAuthorizedIntegration deletes an org-level Authorized Integration (site-admin only).
func DeleteOrgAuthorizedIntegration(ctx *context.APIContext) {
	org, ok := getOrgByNameParam(ctx)
	if !ok {
		return
	}
	id := ctx.ParamsInt64(":id")
	if err := auth.DeleteAuthorizedIntegrationByID(ctx, id, org.ID); err != nil {
		if errors.Is(err, util.ErrNotExist) {
			ctx.NotFound()
		} else {
			ctx.Error(http.StatusInternalServerError, "DeleteAuthorizedIntegrationByID", err)
		}
		return
	}
	ctx.Status(http.StatusNoContent)
}
