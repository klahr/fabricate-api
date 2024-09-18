// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Env struct {
	Default
	WorkspaceId int64     `json:"-" gorm:"index;foreignKey:WorkspaceId"`
	Workspace   Workspace `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Name        string    `json:"name" gorm:"type:varchar(64)"`
	Value       string    `json:"value" gorm:"type:varchar(64)"`
}
