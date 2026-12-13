// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package admin

import (
	"errors"
	"net/http"
	"strings"

	auth_model "forgejo.org/models/auth"
	"forgejo.org/models/db"
	user_model "forgejo.org/models/user"
	"forgejo.org/modules/optional"
	"forgejo.org/modules/util"
	"forgejo.org/modules/web"
	auth_service "forgejo.org/services/auth"
	"forgejo.org/services/context"
)

func getUserParam(ctx *context.APIContext) (*user_model.User, bool) {
	user := ctx.User()
	if user == nil {
		ctx.NotFound()
		return nil, false
	}
	return user, true
}

// ListUserAuthorizedIntegrations lists all Authorized Integrations for a user (site-admin only).
func ListUserAuthorizedIntegrations(ctx *context.APIContext) {
	user, ok := getUserParam(ctx)
	if !ok {
		return
	}
	list, err := db.Find[auth_model.AuthorizedIntegration](ctx, auth_model.ListAuthorizedIntegrationOptions{
		UserID: optional.Some(user.ID),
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

// CreateUserAuthorizedIntegration creates a Forgejo Actions (Local) Authorized Integration for a user (site-admin only).
func CreateUserAuthorizedIntegration(ctx *context.APIContext) {
	user, ok := getUserParam(ctx)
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

	ai := &auth_model.AuthorizedIntegration{
		UserID:           user.ID,
		Scope:            scope,
		ResourceAllRepos: allRepos,
		Name:             strings.TrimSpace(opt.Name),
		Description:      opt.Description,
		UI:               auth_model.AuthorizedIntegrationUIForgejoActionsLocal,
		Issuer:           actionsLocalIssuer,
		ClaimRules:       rules,
	}
	// Use the service layer so scope/resource validation applies; the org-level
	// handler predates it.
	if err := auth_service.InsertAuthorizedIntegration(ctx, ai, nil); err != nil {
		ctx.Error(http.StatusInternalServerError, "InsertAuthorizedIntegration", err)
		return
	}
	ctx.JSON(http.StatusCreated, toAuthorizedIntegrationResponse(ai))
}

// EditUserAuthorizedIntegration updates a user-level Authorized Integration (site-admin only).
func EditUserAuthorizedIntegration(ctx *context.APIContext) {
	user, ok := getUserParam(ctx)
	if !ok {
		return
	}
	id := ctx.ParamsInt64(":id")
	ai, err := auth_model.GetAuthorizedIntegrationByUI(ctx, user.ID, auth_model.AuthorizedIntegrationUIForgejoActionsLocal, id)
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
		ai.UI = auth_model.AuthorizedIntegrationUIForgejoActionsLocal
	}

	if err := auth_service.UpdateAuthorizedIntegration(ctx, ai, nil); err != nil {
		ctx.Error(http.StatusInternalServerError, "UpdateAuthorizedIntegration", err)
		return
	}
	ctx.JSON(http.StatusOK, toAuthorizedIntegrationResponse(ai))
}

// DeleteUserAuthorizedIntegration deletes a user-level Authorized Integration (site-admin only).
func DeleteUserAuthorizedIntegration(ctx *context.APIContext) {
	user, ok := getUserParam(ctx)
	if !ok {
		return
	}
	id := ctx.ParamsInt64(":id")
	if err := auth_model.DeleteAuthorizedIntegrationByID(ctx, id, user.ID); err != nil {
		if errors.Is(err, util.ErrNotExist) {
			ctx.NotFound()
		} else {
			ctx.Error(http.StatusInternalServerError, "DeleteAuthorizedIntegrationByID", err)
		}
		return
	}
	ctx.Status(http.StatusNoContent)
}
