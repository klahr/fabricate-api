// SPDX-License-Identifier: GPL-2.0-or-later
package model

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Default struct {
	ID        uint         `json:"-" gorm:"primarykey"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	DeletedAt sql.NullTime `json:"-" gorm:"index"`
	Uuid      string       `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
}

func (d *Default) BeforeCreate(tx *gorm.DB) (err error) {
	if d.Uuid == "" {
		d.Uuid = uuid.New().String()
	}
	return
}
