// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Repository struct {
	Default
	WorkspaceId int64  `json:"-"`
	Uri         string `json:"uri"`
}
