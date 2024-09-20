package model

import (
	"database/sql"
	"strings"
)

type ApiKey struct {
	Default
	Name      string       `json:"name"`
	Prefix    string       `json:"prefix"`
	ClientId  string       `json:"client_id"`
	Hash      string       `json:"-"`
	Scopes    string       `json:"scopes"`
	SoftLimit int64        `json:"soft_limit"`
	HardLimit int64        `json:"hard_limit"`
	AccountId uint         `json:"-" gorm:"not null;index;foreignKey:AccountId"`
	RevokedAt sql.NullTime `json:"revoked_at"`
}

func (a *ApiKey) HasScope(scope string) bool {
	s := strings.Split(a.Scopes, " ")
	for i := range s {
		if s[i] == scope {
			return true
		}
	}
	return false
}
