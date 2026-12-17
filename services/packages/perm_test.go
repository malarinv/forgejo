// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

package packages

import (
	"testing"

	"forgejo.org/models/perm"

	"github.com/stretchr/testify/require"
)

// An owner that failed to resolve reached owner.IsOrganization() and panicked
// the request handler (GET /v2/<owner>/<type>/<name>/tags/list with an unknown
// owner). No owner means no package access.
func TestDeterminePackageAccessModeNilOwner(t *testing.T) {
	mode, err := DeterminePackageAccessMode(t.Context(), nil, nil)
	require.NoError(t, err)
	require.Equal(t, perm.AccessModeNone, mode)
}
