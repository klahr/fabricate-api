package model

type Organization struct {
	Default
	AccountId uint    `json:"-" gorm:"not null;index;foreignKey:AccountId"`
	Account   Account `json:"-" gorm:"constraint:OnUpdate:CASCADE,constraint:OnDelete:CASCADE;"`
	Name      string  `json:"name" gorm:"type:varchar(128)"`
}
