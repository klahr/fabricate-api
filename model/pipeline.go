// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Pipeline struct {
	Default
	WorkspaceId uint `json:"-" gorm:"not null;index;"`
	// BuildSteps  []BuildStep `json:"build_steps"`
}
