// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Mount struct {
	Default
	WorkspaceId uint      `json:"-" gorm:"not null;index;foreignKey:WorkspaceId"`
	Workspace   Workspace `json:"-" gorm:"constraint:OnUpdate:CASCADE,constraint:OnDelete:CASCADE;"`
	Source      string    `json:"source"`
	Target      string    `json:"target"`
}
