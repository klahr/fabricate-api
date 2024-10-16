package model

type AccountRoles struct {
	Default
	AccountId      uint         `json:"-" gorm:"not null;index;uniqueIndex:account_organization_unique,priority:1;foreignKey:AccountId"`
	Account        Account      `json:"-" gorm:"constraint:OnUpdate:CASCADE,constraint:OnDelete:CASCADE;"`
	OrganizationId uint         `json:"-" gorm:"not null;index;uniqueIndex:account_organization_unique,priority:2;foreignKey:OrganizationId"`
	Organization   Organization `json:"-" gorm:"constraint:OnUpdate:CASCADE,constraint:OnDelete:CASCADE;"`
	Roles          uint         `json:"roles"`
}
