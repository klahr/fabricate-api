// SPDX-License-Identifier: GPL-2.0-or-later
package model

import "time"

type Default struct {
	Id        int64     `json:"-" gorm:"primaryKey"`
	CreatedAt time.Time `json:"created_at"`
	Uuid      string    `json:"uuid"`
}
