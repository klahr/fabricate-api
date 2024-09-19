// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Item struct {
	Default
	WorkspaceId     uint      `json:"-" gorm:"not null;index;foreignKey:WorkspaceId"`
	Workspace       Workspace `json:"-" gorm:"constraint:OnUpdate:CASCADE,constraint:OnDelete:CASCADE;"`
	Source          string    `json:"source"`
	TargetDirectory string    `json:"target_directory"`
}
