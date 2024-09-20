package model

type Account struct {
	Default
	Username     string `json:"username" gorm:"type:varchar(128)"`
	DisplayName  string `json:"display-name" gorm:"type:varchar(128)"`
	Password     string `json:"-"`
	PasswordSalt string `json:"-"`
}
