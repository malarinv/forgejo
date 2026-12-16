// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

package forgejo_migrations

import (
	"code.forgejo.org/xorm/xorm"
)

func init() {
	registerMigration(&Migration{
		Description: "Allow multiple package cleanup rules per owner and type",
		Upgrade:     allowMultiplePackageCleanupRules,
	})
}

func allowMultiplePackageCleanupRules(x *xorm.Engine) error {
	if err := dropIndexIfExists(x, "package_cleanup_rule", "UQE_package_cleanup_rule_s"); err != nil {
		return err
	}

	// Sync the columns with a non-unique composite index and the reconciler
	// marker. IgnoreDropIndices keeps every other existing index untouched.
	type PackageCleanupRule struct {
		OwnerID      int64  `xorm:"INDEX(s) NOT NULL DEFAULT 0"`
		Type         int    `xorm:"INDEX(s) NOT NULL"`
		ReconciledBy string `xorm:"VARCHAR(64) NOT NULL DEFAULT ''"`
	}

	_, err := x.SyncWithOptions(
		xorm.SyncOptions{IgnoreDropIndices: true},
		new(PackageCleanupRule),
	)
	return err
}
