// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Env struct {
	Default
	WorkspaceId uint      `json:"-" gorm:"not null;index;foreignKey:WorkspaceId"`
	Workspace   Workspace `json:"-" gorm:"constraint:OnUpdate:CASCADE,constraint:OnDelete:CASCADE;"`
	Name        string    `json:"name" gorm:"type:varchar(64)"`
	Value       string    `json:"value" gorm:"type:varchar(64)"`
}
