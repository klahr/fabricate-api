// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Hook struct {
	Default
	When        string `json:"when"`
	Url         string `json:"url"`
	WorkspaceId int64  `json:"-" gorm:"index"`
}
