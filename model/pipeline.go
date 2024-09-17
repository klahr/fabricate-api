// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Pipeline struct {
	WorkspaceId int64       `json:"-" gorm:"index"`
	BuildSteps  []BuildStep `json:"build_steps" gorm:"many2many:build_steps"`
}
