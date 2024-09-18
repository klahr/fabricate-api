// SPDX-License-Identifier: GPL-2.0-or-later
package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Default struct {
	gorm.Model
	Uuid string `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
}

func (d *Default) BeforeCreate(tx *gorm.DB) (err error) {
	if d.Uuid == "" {
		d.Uuid = uuid.New().String()
	}
	return
}
