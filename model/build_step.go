// SPDX-License-Identifier: GPL-2.0-or-later
package model

type BuildStep struct {
	Default
	PipelineId uint       `json:"-" gorm:"not null;index;foreignKey:PipelineId"`
	Pipeline   Pipeline   `json:"-" gorm:"constraint:OnUpdate:CASCADE,constraint:OnDelete:CASCADE;"`
	Name       string     `json:"name"`
	Source     string     `json:"source"`
	Next       *BuildStep `json:"next" gorm:"foreignKey:NextId"`
	NextId     *uint      `json:"-"`
}
