// SPDX-License-Identifier: GPL-2.0-or-later
package model

import "time"

type Default struct {
	Id        int64     `json:"-"`
	Timestamp time.Time `json:"-"`
	Uuid      string    `json:"uuid"`
}
