package controller

import (
	"net/http"

	"git.sr.ht/~klahr/fabricate-api/config"
	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"git.sr.ht/~klahr/fabricate-api/security"
	"github.com/gin-gonic/gin"
)

func ApiKeys(c *gin.Context) {
	var apiKeys []model.ApiKey
	if err := database.DB.Find(&apiKeys).Error; err != nil {
		RespondWithError(c, http.StatusNotFound, -1, err.Error())
		return
	}
	c.JSON(http.StatusOK, apiKeys)
}

func ApiKeysCreate(c *gin.Context) {
	type request struct {
		Name string `json:"name"`
	}

	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	var account model.Account
	if err := database.DB.Where("uuid=?", c.GetString("account_uuid")).First(&account).Error; err != nil {
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	originalKey := security.RandomSha256()
	hashedOriginalKey := security.ComputeHmac256(originalKey, config.AppConfig.Auth.HashingSecret)

	prefix := security.GenerateUuidWithFixedLength(7)
	apiKey := model.ApiKey{
		Name:      req.Name,
		ClientId:  security.GenerateUuidWithFixedLength(32),
		Prefix:    prefix,
		Hash:      hashedOriginalKey,
		AccountId: account.ID,
		SoftLimit: config.AppConfig.Api.DefaultSoftLimit,
		HardLimit: config.AppConfig.Api.DefaultHardLimit,
		//Scopes:    auth.AuthScopeUser,
	}

	if err := database.DB.Create(&apiKey).Error; err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	type response struct {
		ApiKey string `json:"api_key"`
	}
	c.JSON(http.StatusOK, response{
		ApiKey: prefix + "." + originalKey,
	})
}
