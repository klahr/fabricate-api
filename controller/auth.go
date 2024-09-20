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
	"github.com/golang-jwt/jwt"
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

	var scopes string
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

		var apiKey model.ApiKey
		hashedOriginalKey := security.ComputeHmac256(v[1], config.AppConfig.Auth.HashingSecret)
		if err := database.DB.Where("hash=?", hashedOriginalKey).Where("prefix=?", v[0]).Where("client_id=?", req.ClientId).First(&apiKey).Error; err != nil {
			RespondWithError(c, http.StatusUnauthorized, -1, "invalid api key")
			return
		}

		if apiKey.RevokedAt.Valid {
			RespondWithError(c, http.StatusUnauthorized, -1, "api key has been revoked")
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

		apiKeyScopes := strings.Split(apiKey.Scopes, " ")
		accountRoles := strings.Split(account.Roles, " ")
		var first = true
		for _, s := range req.Scopes {
			for _, t := range accountRoles {
				if s == t {
					for _, u := range apiKeyScopes {
						if s == u {
							if first {
								first = false
							} else {
								scopes += " "
							}
							scopes += s
						}
					}
				}
			}
		}
	} else if req.GrantType == "refresh_token" {
		if token, err := auth.ValidateToken(req.RefreshToken); token != nil {
			t, _ := jwt.Parse(req.RefreshToken, func(token *jwt.Token) (interface{}, error) {
				secretKey := []byte(config.AppConfig.Auth.HashingSecret)
				return secretKey, nil
			})
			claims := t.Claims.(jwt.MapClaims)
			accountUuid := claims["sub"].(string)

			if err := database.DB.Where("uuid=?", accountUuid).First(&account).Error; err != nil {
				RespondWithError(c, http.StatusUnauthorized, -1, "invalid username or password")
				return
			}
		} else {
			RespondWithError(c, http.StatusUnauthorized, -1, err.Error())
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

	var apiKey model.ApiKey
	hashedOrignalKey := security.ComputeHmac256(v[1], config.AppConfig.Auth.HashingSecret)
	if err := database.DB.Where("hash=?", hashedOrignalKey).Where("prefix=?", v[0]).Where("client_id=?", req.ClientId).First(&apiKey).Error; err != nil {
		RespondWithError(c, http.StatusUnauthorized, -1, "invalid api key")
		return
	}

	accessToken, err := auth.GenerateToken(account.Uuid, req.ClientId, scopes, time.Now().Add(time.Second*time.Duration(config.AppConfig.Auth.AccessTokenLifetime)).Unix())
	if err != nil {
		RespondWithError(c, http.StatusInternalServerError, -1, err.Error())
		return
	}

	refreshToken, err := auth.GenerateToken(account.Uuid, req.ClientId, scopes, time.Now().Add(time.Second*time.Duration(config.AppConfig.Auth.RefreshTokenLifetime)).Unix())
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
		Scope        string `json:"scope"`
	}{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    config.AppConfig.Auth.AccessTokenLifetime,
		Scope:        scopes,
	}
	c.JSON(http.StatusOK, response)
}
