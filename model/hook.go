// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Hook struct {
	Default
	ProjectId uint    `json:"-" gorm:"not null;index;foreignKey:ProjectId"`
	Project   Project `json:"-" gorm:"constraint:OnUpdate:CASCADE,constraint:OnDelete:CASCADE;"`
	When      string  `json:"when"`
	Url       string  `json:"url"`
}
