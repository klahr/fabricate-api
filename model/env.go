// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Env struct {
	Default
	WorkspaceId int64  `json:"-" gorm:"index"`
	Name        string `json:"name"`
	Value       string `json:"value"`
}
