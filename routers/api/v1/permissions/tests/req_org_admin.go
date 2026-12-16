// Copyright 2026 The Forgejo Authors.
// SPDX-License-Identifier: GPLv3-or-later

package tests

import (
	"testing"

	org_model "forgejo.org/models/organization"
	"forgejo.org/models/perm"
	user_model "forgejo.org/models/user"
	apiv1_permissions "forgejo.org/routers/api/v1/permissions"
	"forgejo.org/tests/forgery"
)

var _ = registerFunctionTest(apiv1_permissions.ReqOrgAdmin, functionTest{
	testCases: []*testCase{
		{
			// pass because the doer is the owner of the org
			data: newTestData(map[string]string{
				"org":    "ReqOrgAdminOrg",
				"setOrg": "true",
			}, newSharedData().
				SetDoer(),
			),
		},
		{
			// pass because the doer is a site admin even though it is not
			// part of the org
			data: newTestData(map[string]string{
				"org":      "ReqOrgAdminOrg",
				"orgOwner": "ReqOrgAdminOrgOwner",
				"setOrg":   "true",
			}, newSharedData().
				SetDoer().
				SetDoerAdmin(true),
			),
		},
		{
			// pass because the doer is a member of a team with admin access
			data: newTestData(map[string]string{
				"org":        "ReqOrgAdminOrg",
				"orgOwner":   "ReqOrgAdminOrgOwner",
				"setOrg":     "true",
				"createTeam": "true",
				"teamAdmin":  "true",
			}, newSharedData().
				SetDoer(),
			),
		},
		{
			// fail because the doer is only in a write team
			data: newTestData(map[string]string{
				"org":        "ReqOrgAdminOrg",
				"orgOwner":   "ReqOrgAdminOrgOwner",
				"setOrg":     "true",
				"createTeam": "true",
			}, newSharedData().
				SetDoer(),
			),
			error: "Must be an organization admin",
		},
		{
			// fail because the doer is not a member of the org
			data: newTestData(map[string]string{
				"org":      "ReqOrgAdminOrg",
				"orgOwner": "ReqOrgAdminOrgOwner",
				"setOrg":   "true",
			}, newSharedData().
				SetDoer(),
			),
			error: "Must be an organization admin",
		},
		{
			// fail because the context org is not set
			data: newTestData(map[string]string{
				"setOrg": "true",
			}, newSharedData()),
			error: "reqOrgAdmin: unprepared context",
		},
	},
	sequenceFilter: []string{
		"APIAuthorization",
		"TokenRequiresScopes",
		"ReqOrgAdmin",
	},
	fulfillNeeds: func(t *testing.T, data *testData) {
		t.Helper()
		data.SetDefault("org", "ReqOrgAdminOrg")
		data.SetDefault("setOrg", "true")
	},
	interpret: func(t *testing.T, permissions *apiv1_permissions.Permissions, data *testData) {
		orgOwner := data.shared.DoerName()
		if data.Has("orgOwner") {
			orgOwner = data.Get("orgOwner")
		}
		var org *org_model.Organization
		if data.Has("org") {
			fixtureCreateUser(t, &user_model.User{Name: orgOwner, AllowCreateOrganization: true})
			org = fixtureCreateOrg(t, &org_model.Organization{Name: data.Get("org")}, &user_model.User{Name: orgOwner})
		}

		if data.Get("setOrg") == "true" {
			permissions.SetOrganization(org)
		}

		if data.Get("createTeam") == "true" {
			mode := perm.AccessModeWrite
			if data.Get("teamAdmin") == "true" {
				mode = perm.AccessModeAdmin
			}
			fixtureCreateTeam(t, org, data.shared.DoerName(), &forgery.CreateTeamOptions{
				Name: "ReqOrgAdminTeam",
				Mode: mode,
			})
		}
	},
})
