// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Workspace struct {
	Default
	Name         string       `json:"name"`
	Envs         []Env        `json:"envs" gorm:"foreignKey:WorkspaceId"`
	Image        string       `json:"image"`
	Packages     []Package    `json:"packages" gorm:"foreignKey:WorkspaceId"`
	Repositories []Repository `json:"repositories" gorm:"foreignKey:WorkspaceId"`
}
