// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

package setting

import (
	"testing"

	"forgejo.org/models/organization"
	user_model "forgejo.org/models/user"
	"forgejo.org/services/context"
	"forgejo.org/services/contexttest"

	"github.com/stretchr/testify/assert"
)

func TestAuthorizedIntegrationOwnerAndLinkPrefix(t *testing.T) {
	userCtx, _ := contexttest.MockContext(t, "user/settings/authorized-integrations")
	userCtx.Doer = &user_model.User{ID: 7, Name: "alice"}

	assert.Equal(t, int64(7), authorizedIntegrationOwner(userCtx).ID)
	assert.Equal(t, "/user/settings/authorized-integrations", authorizedIntegrationLinkPrefix(userCtx))

	orgCtx, _ := contexttest.MockContext(t, "org/tools/settings/authorized-integrations")
	orgCtx.Doer = &user_model.User{ID: 7, Name: "alice"}
	orgCtx.Org = &context.Organization{
		Organization: &organization.Organization{ID: 16, Name: "tools"},
		OrgLink:      "/org/tools",
	}

	assert.Equal(t, int64(16), authorizedIntegrationOwner(orgCtx).ID)
	assert.Equal(t, "/org/tools/settings/authorized-integrations", authorizedIntegrationLinkPrefix(orgCtx))
}
