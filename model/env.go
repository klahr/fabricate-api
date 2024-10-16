// SPDX-License-Identifier: GPL-2.0-or-later
package model

type Env struct {
	Default
	Name  string `json:"name" gorm:"type:varchar(64)"`
	Value string `json:"value" gorm:"type:varchar(64)"`
}
