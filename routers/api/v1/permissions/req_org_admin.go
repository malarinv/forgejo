// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

package permissions

import (
	"net/http"

	"forgejo.org/models/organization"
)

// ReqOrgAdmin allows an organization owner, a member of a team with admin
// access in the organization, or a site admin.
func ReqOrgAdmin(ctx Context) {
	if IsUserSiteAdmin(ctx) {
		return
	}

	var orgID int64
	if ctx.Organization() != nil {
		orgID = ctx.Organization().ID
	} else if ctx.Team() != nil {
		orgID = ctx.Team().OrgID
	} else {
		ctx.Error(http.StatusInternalServerError, "", "reqOrgAdmin: unprepared context")
		return
	}

	isAdmin, err := organization.IsOrganizationAdmin(ctx.Context(), orgID, ctx.Doer().ID)
	if err != nil {
		ctx.Error(http.StatusInternalServerError, "IsOrganizationAdmin", err)
		return
	} else if !isAdmin {
		if ctx.Organization() != nil {
			ctx.Error(http.StatusForbidden, "", "Must be an organization admin")
		} else {
			ctx.NotFound()
		}
	}
}
