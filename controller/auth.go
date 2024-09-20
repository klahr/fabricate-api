package controller

import (
	"net/http"
	"strings"
	"time"

	"git.sr.ht/~klahr/fabricate-api/auth"
	"git.sr.ht/~klahr/fabricate-api/config"
	"git.sr.ht/~klahr/fabricate-api/database"
	"git.sr.ht/~klahr/fabricate-api/model"
	"git.sr.ht/~klahr/fabricate-api/security"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func Auth(c *gin.Context) {
	type request struct {
		GrantType    string   `json:"grant_type"`
		ClientId     string   `json:"client_id"`
		ClientSecret string   `json:"client_secret"`
		Username     string   `json:"username"`
		Password     string   `json:"password"`
		RefreshToken string   `json:"refresh_token"`
		Scopes       []string `json:"scopes"`
	}

	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, http.StatusBadRequest, -1, err.Error())
		return
	}

	var account model.Account

	if req.GrantType == "password" {
		if req.ClientId == "" {
			RespondWithError(c, http.StatusUnauthorized, -1, "missing client_id")
			return
		}
		v := strings.Split(req.ClientSecret, ".")
		if len(v) != 2 {
			RespondWithError(c, http.StatusUnauthorized, -1, "invalid client_secret")
			return
		}
		if err := database.DB.Where("username=?", req.Username).First(&account).Error; err != nil {
			RespondWithError(c, http.StatusUnauthorized, -1, "invalid username or password")
			return
		}

		p := security.Password{}
		if !p.IsMatching(req.Password, account.Password, account.PasswordSalt) {
			RespondWithError(c, http.StatusUnauthorized, -1, "invalid username or password")
			return
		}
	} else {
		RespondWithError(c, http.StatusBadRequest, -1, "invalid grant_type")
		return
	}

	v := strings.Split(req.ClientSecret, ".")
	if len(v) != 2 {
		RespondWithError(c, http.StatusUnauthorized, -1, "invalid client_secret")
		return
	}

	hashedOrignalKey := security.ComputeHmac256(v[1], config.AppConfig.Auth.HashingSecret)
	if hashedOrignalKey != config.AppConfig.Auth.Hash {
		RespondWithError(c, http.StatusUnauthorized, -1, "invalid client_secret")
		return
	}

	accessToken, err := auth.GenerateToken(account.Uuid, req.ClientId, "", time.Now().Add(time.Second*time.Duration(config.AppConfig.Auth.AccessTokenLifetime)).Unix())
	if err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	refreshToken, err := auth.GenerateToken(account.Uuid, req.ClientId, "", time.Now().Add(time.Second*time.Duration(config.AppConfig.Auth.RefreshTokenLifetime)).Unix())
	if err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	database.DB.Model(&account).UpdateColumn("last_seen_at", time.Now())

	response := struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int64  `json:"expires_in"`
		//		Scope        string `json:"scope"`
		//		Lang string `json:"lang"`
	}{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    config.AppConfig.Auth.AccessTokenLifetime,
		//		Scope:        scopes,
		//		Lang: lang,
	}
	c.JSON(http.StatusOK, response)
}

func AuthKey(c *gin.Context) {
	orignalKey := security.RandomSha256()
	hashedOriginalKey := security.ComputeHmac256(orignalKey, config.AppConfig.Auth.HashingSecret)
	prefix := strings.ReplaceAll(uuid.New().String(), "-", "")

	time.Sleep(2 * time.Second)

	c.JSON(http.StatusOK, gin.H{
		"client_id":     security.RandomSha256(),
		"client_secret": prefix + "." + orignalKey,
		"hash":          hashedOriginalKey,
	})
}
