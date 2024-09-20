package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/auth"
	"git.sr.ht/~klahr/fabricate-api/config"
	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"git.sr.ht/~klahr/fabricate-api/security"
	"github.com/gin-gonic/gin"
)

func Setup(c *gin.Context) {
	var count int64
	if err := database.DB.Model(&model.Account{}).Count(&count).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	if count > 0 {
		RespondWithError(c, http.StatusConflict, -1, "already set up")
		return
	}

	p := security.Password{}
	if err := p.Create("admin"); err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	account := model.Account{
		Username:     "admin",
		DisplayName:  "Administrator",
		Roles:        "user admin",
		Password:     p.Value,
		PasswordSalt: p.Salt,
	}

	if err := database.DB.Create(&account).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	originalKey := security.RandomSha256()
	hashedOriginalKey := security.ComputeHmac256(originalKey, config.AppConfig.Auth.HashingSecret)

	prefix := security.GenerateUuidWithFixedLength(7)
	apiKey := model.ApiKey{
		Name:      "Admin",
		ClientId:  security.GenerateUuidWithFixedLength(32),
		Prefix:    prefix,
		Hash:      hashedOriginalKey,
		AccountId: account.ID,
		SoftLimit: config.AppConfig.Api.DefaultSoftLimit,
		HardLimit: config.AppConfig.Api.DefaultHardLimit,
		Scopes:    auth.RoleAdmin,
	}

	if err := database.DB.Create(&apiKey).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"username":      "admin",
		"password":      "admin",
		"client_secret": prefix + "." + originalKey,
		"client_id":     apiKey.ClientId,
	})
}
