// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Workspace struct {
	Default
	Name string `json:"name" gorm:"type:varchar(64)"`
	//	Envs         []Env        `json:"envs" gorm:"foreignKey:WorkspaceId"`
	Image string `json:"image" gorm:"type:varchar(64)"`
	// Packages     []Package    `json:"packages" gorm:"foreignKey:WorkspaceId"`
	// Repositories []Repository `json:"repositories" gorm:"foreignKey:WorkspaceId"`
}
