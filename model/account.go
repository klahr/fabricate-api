package model

import "gopkg.in/guregu/null.v4/zero"

type Account struct {
	Default
	Username     string    `json:"username" gorm:"type:varchar(128);uniqueIndex:account_username"`
	DisplayName  string    `json:"display_name" gorm:"type:varchar(128)"`
	Password     string    `json:"-"`
	PasswordSalt string    `json:"-"`
	LastSeenAt   zero.Time `json:"last_seen_at"`
	Roles        string    `json:"roles"`
}
